# Group join draft: one join of a check to its stage-4 group and one group set (L-181JGZ, L-182JGZ) -- designer t-9839JGZ (09.12.2026), split from the tests-row gaps draft round 4

## Head

- Split per Architect L-191JGZ (09.12.2026). Moved verbatim from forge/specs/20261209-tests-row-gaps-draft.md round 4 (git 752b5910, "the remainder" below): TR22, TR27, TR28, TR29, TR31, TR32 and the K12 clause of TR7 as TR7b (C3-1 K16, C3-2 K12). The remainder keeps the D1 and `delivery` leave passages with N9-N11 and cites this file by its passage keys. TR ids keep their round-4 numbers; TR7b is the one new id (passage-id list of both files = round 4's list plus TR7b).
- Lead r1 (09.12.2026): F1-F7 of critic t-9849JGZ (forge/specs/reviews/20261209-group-join-review.md) applied verbatim, F4 by its proposal (a label with an empty list is absent); TA9's wording as TR35; draft 2's TR10 seam as F7 says.
- TR7 split: TR7b here holds the K12 clause on TR7's own Old «C3-7 rows | C3-7;» at HEAD (once in part3, Grep this split); the remainder's TR7 keeps K10, K11 on the same Old. Each New keeps the Old at its head, so each Old stands once in its base in either order; this file applies first (rows K10, K11, then K12). No Old taken from TR7's New tail (the Lead's fallback not needed).
- The Architect's correction (L-191JGZ): with no label `stage_groups` returns `[None]` even when that list is empty; `None` stands beside labels only when its list is not empty. TR27 and s5 read so already: no edit.
- Rulings r3 (Architect, L-188JGZ, 09.12.2026): N1, N2 as answered; L-188JGZ homed the join in C3-1 (queue L-190JGZ).
- Rulings r4 (Architect, L-190JGZ, 09.12.2026): N7, N8 as ruled.

## Revision lines moved (re-review t-9847JGZ; L-190JGZ)

- N7 -> one group's list, K12 row -> TR28, TR7b, s4, s6
- N8 -> `stage_groups`, K16 rows, C4-1 reads it -> TR27, TR22, TR32, s1, s3-s7
- N10 (its K16 and K12 test lines) -> TR31, TR7b, s6; the rest of N10 in the remainder

- designer: this file. manifest-skip: readers list -- none attached to the brief; own Grep over READER_ROOTS less RECORDS (section 7). manifest-skip: builder `test:` table -- spec passages; tests per passage in section 6.
- owns: this file. Apply: the Lead edits frame (2a: TR22), part3 (C3-1: TR27, TR31; C3-2: TR28, TR7b), part3b (C4-1: TR32; C4-2: TR29). Factory streams, each with owns: C3-1's (`record.py`, `record-schema.yaml`, `test_record.py`: TR27, TR31, TR22); C3-2's (`context.py`, `test_rows.py`: TR28, TR7b); C4-1's (`run_stage.py`, `test_run_stage.py`: TR32); C4-2's (`critic.py`: TR29). The same streams carry the remainder's passages for their cards.
- Base and apply order: parts at HEAD; each Old found exactly once in its base (section 9). This file applies before the remainder (its TR10, TR12 cite `record.group_checks`; L-191JGZ). TR29 after TC-1b J3; TR31 either order with TC-1a TA6; TR32 either order with TC-1a TA9; TR7b at HEAD, before the remainder's TR7 (either order holds).
- Fix the class: the join's word-holders `context.py`, J3 (TR28, TR29); callers of `group_checks` at each argument value walked in TR27 (L-190JGZ); the other `check_group` readers (TR22) change in their cards' streams in the remainder (TR8, TR10, TR12, TR15).
- Size: estimate, not verified (no shell), about 15,000 B (this file), about 37,500 B (the remainder): each under the cap; the Lead measures.

### facts: (claim | where read; moved from round 4)

| # | claim | where read |
|---|---|---|
| f18 | `checks` carry no group (Row `group` from the launch; `plan` `grouped: no`); `check_group` "none -> one group", readers `context.py`, `run_stage.py` | frame 2a (Read) |
| f19 | TC-1b J3/J4 write the join in words | TC-1b (Read) |

### Contradictions noticed in the brief

1. "TR ids keep their numbers in both files" and the test "the passage-id list of both files equals round 4's list" against "TR7 split names both halves" with every id in exactly one file: the K12 half needs an id of its own. Taken: TR7b (the Lead's name); the expected list is round 4's plus TR7b.
2. The Lead's fallback puts TR7b "applied after TR7" while L-191JGZ applies this file first: not needed, TR7b stands on TR7's HEAD Old (Head).
3. Round 4's four contradictions (D1, the leave) stand in the remainder.

## 1. The subject, the walk

- THE SUBJECT (L-191JGZ): one meaning with one home -- the join of a check to its stage-4 group (`record.group_checks`) and the set of groups (`record.stage_groups`), both C3-1 Library; every reader calls them, none derives a group or the set itself (TR27).
- PRODUCERS: `record.group_checks`, `record.stage_groups` <- C3-1's stream (TR27); the `tests` check list <- `context.py` (C3-2, TR28); one launch per group <- `run_stage.py` (C4-1, TR32). Readers (TR22): `context.py`, `run_stage.py`, `exit_check.py` D1 and stage-4 scope, `docs_build.py` facts `--group`, `critic.py` G4 checklist.
- Invariants touched (round 4 s1, the join's halves), each with its DoD check:
  - AR one form per meaning, P31: one join (`record.group_checks`) and one group set (`record.stage_groups`), the one group alike. Check: C3-1 K16, C3-2 K12 (one join).
  - AR-22 (W1 walks leaves and field readers): `check_group` gains readers (TR22). Check: C3-1 W1 over `record-schema.yaml`.
  - frame 2a (none -> the one group): a check with no live expectation -> the one group, never dropped; no label -> `[None]` (s4). Check: C3-1 K16.
  - RULES Continuity (every required list declares its empty outcome): `group_checks` of a label no expectation carries -> an empty list, never an error (TR27). Check: C3-1 K16.
- Variety walk (frame section 1): axis 11 -- a check's group by the join; unknown -> one group (round 4 s1; the file per group stands in the remainder). Axes 1-10, 12, 13: none -- nothing there changes for the join (axes 6, 9, 10 walked in the remainder).
- Checks added or altered (owner; class): due through the join (data; xref), C3-1 K16; the `tests` check list (data, `context.py`; xref), C3-2 K12.
- Direction of error (`check_group` now read by gating tools, TR22): never "not owed" for a group the join gives a manual check. Adversarial inputs (round 4 s1, the join's): CHK-5 with `check_group: B` and no row `group` -> owed by B; every expectation labelled, a manual check under no live expectation -> a `None` group owes it.
- project differs / free agent (factory/RULES.md, Universality): C3-1 (`record.group_checks`, `record.stage_groups`), C3-2 (the check list), C4-1, C4-2: n/a -- package-internal. free agent: answered once for the node in the remainder's s1.
- RULES headings walked: Continuity -- above; One action -- one join, one group set; the rest once for the node in the remainder's s1.

## 2. Passages

**TR7b** part3, C3-2 test (the K12 clause of round 4's TR7, split per L-191JGZ; base HEAD, TR7's Old, disjoint from GK-P8, whose Old ends at «| X7, S7;» before this text; the remainder's TR7 stands on the same Old and each New keeps it at its head: either order). Old: «C3-7 rows | C3-7;» New: «C3-7 rows | C3-7; the `tests` check list {`--group B` lists CHK-5, A's not; no `--group` lists CHK-7, not CHK-5; `--group Z` the `none` line; `grouped: no` none} (K12) | L-181JGZ, L-182JGZ;»

**TR22** frame, 2a, expectation `check_group` readers. Old: «F42; readers `context.py`, `run_stage.py`)» New: «F42; readers `context.py`, `run_stage.py`, `exit_check.py` D1 and stage-4 scope, `docs_build.py` facts `--group`, `critic.py` G4 checklist; the group of a check is read through one function, `record.group_checks(story, group)`, the stage-4 groups through one, `record.stage_groups(story)` (C3-1))»

**TR27** part3 (base HEAD), C3-1 Delivers, after Library `permitted` (the keys' tail is TA5's Old). Old: «a `delivery` row's `permission`; a write made under a row revoked later keeps it (C4-3).» New: «a `delivery` row's `permission`; a write made under a row revoked later keeps it (C4-3). Library `group_checks(story, group)`: the one join of a check to its stage-4 group (frame 2a `check_group`, F42): the live `checks` rows whose requirement's live expectation has `check_group` equal to `group`, in record order; `group` `None` (the one group) -> those whose expectation has no `check_group` or that have no live expectation; a label no expectation carries -> an empty list, never an error (nothing of that group: no `manual_pass_report` owed, C3-5); never reads row `group` (N1); `check_group` absent, null, empty or `none` -> the one group; labels compared byte for byte; callers at a label `g` (`--group g`) and at `None` (no `--group`) alike: `context.py`, `exit_check.py` D1 and its stage-4 scope (a group's checks and their obligations, frame 3 SCOPE, C3-3 K8), `docs_build.py facts`, `critic.py` G4, `run_stage.py` `open` and `waiting` (a check of the group with no live case, TC-1a TA9); `stage_groups` at `None`; a label no expectation carries comes only from a hand-typed `--group` (the session, a performer's own `exit_check.py`): the empty list, each caller's empty line; `run_stage.py` launches only `stage_groups` entries. Library `stage_groups(story)`: the one carrier of the stage-4 group set: each distinct `check_group` label `l` of a live expectation whose `group_checks(story, l)` is not empty, in the record order of its first one, then `None` when `group_checks(story, None)` is not empty; no label -> `[None]`; caller `run_stage.py` (C4-1 `waiting`); none derives a group or the set itself (L-182JGZ, L-190JGZ). K16 CHK-5 under `check_group: B` -> in B's list, not A's; unlabelled -> in `None`'s; its expectation revised to `A` -> in A's; an unknown label -> empty; `stage_groups`: labels A, B, CHK-7 unlabelled -> `[A, B, None]`; all labelled -> `[A, B]`; a check under no live expectation -> `None` kept; no label -> `[None]`; two expectations labelled A -> A once; label C on an expectation with no live check -> C absent; `check_group: none` -> in `None`'s list.»

**TR28** part3 (base HEAD), C3-2 Delivers, `context.py` (PR-P25's Old ends before it, TR25's after). Old: «the stage row; its craft pages whole;» New: «the stage row; at a `grouped: yes` stage (`tests`) the group's check list, the live `checks` rows of `record.group_checks(story, g)` with `--group <g>`, of `record.group_checks(story, None)` with none, in order (C3-1; no join of its own); an empty list -> the line `checks of this group: none`, and a label outside `record.stage_groups(story)` adds `; groups: <the set>`; exit 0, never refused; (the window's "exiting group's first" reads this list) a `grouped: no` stage prints no list (`--group explore` at `product`); K12 CHK-5 under `check_group: B`, CHK-7 unlabelled: `--group B` lists CHK-5, `--group A` does not, no `--group` lists CHK-7, not CHK-5; `--group Z`, a label no expectation carries -> the `none` line naming `[B, None]`; `product` no list; its craft pages whole;»

**TR29** part3b, C4-2 Delivers (after TC-1b J3; base J3's New, once there). Old: «the live `checks` rows whose requirement's live expectation names the group in `check_group` (none -> the one group, frame 2a)» New: «the live `checks` rows of `record.group_checks(story, g)` (C3-1; the one group `None` with no `--group`; frame 2a `check_group`)»

**TR31** part3 (base HEAD), C3-1 test (disjoint from TC-1a TA6, whose Old ends at «the artifact no-op;» before this text). Old: «battery (empty, 500/501 rows» New: «`group_checks` and `stage_groups` (K16) | frame 2a F42, L-182JGZ, L-190JGZ; battery (empty, 500/501 rows»

**TR32** part3b (base HEAD), C4-1 Move per state, `waiting` (TC-1a TA9's Old ends with this Old and its New keeps it: either order). Old: «(C3-6; the stage row's value is its default; S2, ruling К).» New: «(C3-6; the stage row's value is its default; S2, ruling К). A `grouped: yes` stage launches one group per entry of `record.stage_groups(story)` (C3-1), `None` with no `--group`; no set derived here (L-190JGZ). K16 (after TC-1a's K15) `stage_groups` `[B, None]` -> two launches up to `parallel_max`, B with `--group B`, the one group with none; `[None]` with no check -> one launch, no `--group`.»

**TR33** frame, section 3 SCOPE BY SECTION (base HEAD, once, in no draft). Old: «Stage-4 rules see the exiting group's rows;» New: «Stage-4 rules see the exiting group's rows (a check and its obligations are a group's through `record.group_checks`, C3-1);»

**TR34** part3b (base HEAD), C4-1 test. Old: «12 states | frame 2a;» New: «12 states | frame 2a; one launch per `stage_groups` entry (K16) | L-190JGZ;»

**TR35** part3b, C4-1 Move per state, `waiting` (after TC-1a TA9; base TA9's New, once there). Old: «when a check of the group with» New: «when a check of `record.group_checks(story, group)` (C3-1) with»

## 3. Keys

New: C3-1 K16 (TR27; test line TR31; K15 is TC-1a's), C3-2 K12 (TR28; test line TR7b), C4-1 K16 (TR32; test line TR34; after TC-1a's K15). No key removed. The remainder's keys (C3-2 K10, K11, C3-5 K11, C3-3 K12) stand there.

## 4. Edges (invariant in brackets; moved from round 4)

- `group_checks` of a label no expectation carries -> empty: no report owed [AR-23]; a check with no live expectation -> the one group, never dropped [frame 2a].
- B and the one group in parallel, CHK-5 under B, CHK-7 unlabelled -> the one group lists CHK-7 only; CHK-5 one `cases` writer [one writer; P31].
- every expectation labelled, a check under no live expectation -> a `None` group launched, owes it; no label -> `[None]` [frame 2a].
- a `grouped: no` stage (`--group explore` at `product`) -> no list [N7].
- an expectation with no `check_group` -> its check belongs to the one group [frame 2a: none -> one group].

## 5. Small choices closed (moved from round 4)

- The join: `record.group_checks(story, group)` (C3-1 Library, TR27); `None` names the one group; K16 in the Library bullet (the keys' tail is TA5's Old).
- Name `stage_groups`; no label -> `[None]` even with an empty list (frame 2a: a `tests` stage always has a group; G3.1 owes the checks).
- "Grouped" read from the stage row's `grouped` column, never the stage's name.

## 6. Tests per passage (strongest first)

Rows stand in the keys and card test lines (s3); here the file and order only.
- TR28, TR7b -> `f/tests/test_rows.py` C3-2 K12 (TR28) | F42.
- TR27, TR31, TR22 -> `f/tests/test_record.py` C3-1 K16 (TR27) | frame 2a F42.
- TR32 -> `f/tests/test_run_stage.py` {one launch per `stage_groups` entry, `None` with no `--group`} | frame 2a.
- TR29 -> TC-1b J5's G4-context row, unchanged.

## 7. Readers of every touched file

- Spec texts (frame 2a, part3 C3-1, C3-2, part3b C4-1, C4-2): round 4's r0 Grep (the remainder's s7): `forge/board/plan.json`, `forge/mechanisms.json`, `forge/refs.json`, `forge/ci-jobs.json`, `README.md`: unchanged.
- `record.py` (C3-1): new `group_checks`, `stage_groups` (TR27; callers per argument value there), each caller changing in its card's stream (TR28, TR29, TR32); every other caller unchanged. `record-schema.yaml`: `check_group` readers widen (TR22); readers `rows.py` W1, `record.py`: unchanged code.
- `context.py` (C3-2): callers `run_stage.py`, the session (commands unchanged; the one group now gets a list, TR28).
- `run_stage.py` (C4-1): callers the launcher, the session (commands unchanged; one launch per `stage_groups` entry, TR32).
- `critic.py` (C4-2): caller `run_stage.py`; TR29 is contract text, J5's G4-context row unchanged.
- `stages.yaml` (C3-2): its `grouped` column read by TR28, TR32: unchanged.
- `exit_check.py`, `docs_build.py`: new callers of `group_checks` -- changes in the remainder's streams (C3-3, C3-5).
- Blind spots: pinned values -- Grep (this split, Grep tool) `(?i)stage_groups|group_checks|check_group` over the repo: in READER_ROOTS less RECORDS 1 file, `forge/board/plan.json` (L-188JGZ's mirror, no reader); positive control `(?i)gate-rules\.yaml`, same scope: 3 files (`forge/budgets.json`, `forge/tests/test_budgets.py`, `forge/tools/size_ratchet.py`); transitive -- the callers above, each in its card's stream; built names -- none (the join builds no path); short stem -- `None` read as the one group, by C3-1 only; stale base -- as the remainder's s7; `dispatch.py context --all --owns` not run (no shell).

## 8. Forks

None open in this file. F-1..F-3 (the remainder's s8, ruled (a) by the Lead, r1) do not touch the join.

## 9. Seams, analogs, trail

- apply order: Head; this file before the remainder (L-191JGZ).
- disjoint, checked (round 4, moved): TR27 vs TA5; TR28 vs PR-P25, the remainder's TR25 (TR28's Old ends before TR25's in the one `context.py` bullet); TR31 vs TA6; TR32 vs TA9 (TA9's Old ends with TR32's, its New keeps it); TR29 after J3 (base J3's New); TR31's Old once in specs, TR32's once in part3b. This split: TR7b vs GK-P8 (TR7's seam); TR7b vs the remainder's TR7 (one Old, each New keeps it at its head).
- analogs (not drafted): none beyond the readers of TR22, which change in the remainder (TR8, TR10, TR12, TR15).
- Read (this split): round 4 of the tests-row gaps draft whole; queue L-190JGZ, L-191JGZ; part3 C3-2 test line (TR7b's Old, once, Grep); `forge/tools/dispatch.py` READER_ROOTS, RECORDS; factory/RULES.md headings. Round 4's r3 reads (C3-1, C3-2 `grouped`, F42, C4-1 `waiting`, TA6, TA9): the remainder's s9.
- Measured: the Lead measured 28 Olds once after r2 (git 38b0e373 s9); TR31, TR32 came in r3; TR7b's Old is TR7's. The Lead re-measures this file's 7 Olds.
