# Group join draft review -- critic t-9849JGZ (09.12.2026), plan gate

Subject: forge/specs/20261209-group-join-draft.md (draft 1, L-191JGZ; L-181JGZ, L-182JGZ). Base HEAD a99e432d. Seam: forge/specs/20261209-tests-row-gaps-draft.md (draft 2).

## Verdict lines

- draft 1 (whole): blocker (unfit) -- 2 blocking findings (F1, F2); failure_class: recon
- TR27: blocker -- caller list misses two code callers (F1); "passed by none" is false (F2); F3-F5 fixes
- TR28: blocker -- the empty list and an unknown label have no stated outcome (F2)
- TR22: fit_with_fixes -- the reader list follows F1
- TR29: fit_with_fixes -- J3's own words of the join stay beside the function (F7)
- TR32: fit_with_fixes -- no key, no test-line row (F6)
- TR31: fit -- K16 on the C3-1 test line; Old once in base (Lead measured)
- TR7b: fit -- K12 row on TR7's Old; the order note is under Seams
- one road (Q12): blocker via F1 -- `exit_check.py`'s stage-4 scope and TC-1a TA9's trigger reach the join by no named road
- every caller at every argument value: blocker via F1, F2
- VARIETY (Q10): fit_with_fixes -- an unknown label gives a silent empty list (F2); label encoding is open (F5)
- tests (Q5): fit_with_fixes -- K16 lacks the duplicate-label and empty-label rows (F3, F4); TR32 has no row (F6); K12's `--group A` row needs a declared outcome (F2)
- factory node: fit -- `project differs:` n/a package-internal per card; `free agent:` answered once in draft 2 s1 (draft 1 s1)
- architecture: fit_with_fixes -- AR one form per meaning, P31 named; frame 3 SCOPE is touched in fact, not named (F1)
- DUPLICATION AND CONSISTENCY: F7 (J3 and draft 2 TR10 restate the join in narrower words)
- CODE QUALITY: none found -- plan gate, no code
- class completeness: walked the callers of `group_checks` and `stage_groups` per argument value (label, `None`, unknown label, empty list); the "group's checks" word-holders in the specs and drafts (Grep `checks? of (the|its) group|group's checks?|exiting group's rows`, positive control: TR10's hit); frame 3 SCOPE with C3-3 K8; C4-1 `waiting`/TA9; J3; TR8, TR10, TR11, TR12; TR7/TR7b
- probe: none -- plan gate, no code to mutate

## Findings

F1. **Two code callers of the join are unnamed** (blocking; TR27, TR22; AR one form per meaning, P31; frame 3 SCOPE; Q12). TR27 names `exit_check.py` for D1 only. Frame 3 SCOPE says "Stage-4 rules see the exiting group's rows", and C3-3 K8 says "group A's exit sees no debt on group B's rows". G4.2 is keyed on checks, and checks are written at `plan`, so they carry no row `group` (N1). Input: B and the one group run in parallel; B exits with CHK-5 run and CHK-7 (the one group's) unrun. If the scope covers all checks, B is refused for CHK-7, which breaks K8. If the scope goes by row `group`, B's own obligations are judged only at the stage's last exit. The spec picks neither, so the C3-3 builder derives the group's checks himself: a second join. Second gap: TC-1a TA9 (forge/specs/20261208-tc1a-stage4-flow-draft.md, C4-1 `waiting`) has `run_stage.py` start the case author "when a check of the group ... has no live `cases` row". That is a join call in `run_stage.py`, and TR27 lists only `open`. Fix, exact text:
- TR27 New: «`exit_check.py` D1, `docs_build.py facts`, `critic.py` G4, `run_stage.py` `open`;» -> «`exit_check.py` D1 and its stage-4 scope (a group's checks and their obligations, frame 3 SCOPE, C3-3 K8), `docs_build.py facts`, `critic.py` G4, `run_stage.py` `open` and `waiting` (a check of the group with no live case, TC-1a TA9);»
- TR22 New: «`exit_check.py` D1,» -> «`exit_check.py` D1 and stage-4 scope,»
- new TR33, frame section 3 SCOPE BY SECTION (Old once in base, in no draft; Grep). Old: «Stage-4 rules see the exiting group's rows;» New: «Stage-4 rules see the exiting group's rows (a check and its obligations are a group's through `record.group_checks`, C3-1);»
- TA9's wording «a check of the group» -> «a check of `record.group_checks(story, group)` (C3-1)». This is TC-1a's passage, outside this node's owns, so the Lead widens the round or opens a node with the TC-1a owner. The C3-3 stream (draft 2) carries the scope call.
- Neighbour, not blocking: C3-2's window clause "the exiting group's first" orders checks by the same join. One clause in TR28 covers it: «(the window's "exiting group's first" reads this list)».

F2. **The empty list and an unknown label have no outcome; TR27's "passed by none" is false** (blocking; TR28, TR27; RULES Continuity "every required list ... declares its empty outcome"; VARIETY). The draft's s7 names the session as a caller of `context.py`. K12's own row `--group A` passes a label that its fixture (CHK-5 under B, CHK-7 unlabelled) gives to no expectation. `explore` at `product` never reaches `group_checks`, because that stage is `grouped: no`. Inputs: `--group b` at `tests` (the label is `B`), or `[None]` when no live check exists (only supplied cases, or every check stale). Output: `group_checks` returns `[]`, and TR28 says nothing about what is printed. Printing nothing looks the same as a `grouped: no` stage. Fix, exact text:
- TR28 New, after «in order (C3-1; no join of its own);» insert «an empty list -> the line `checks of this group: none`, and a label outside `record.stage_groups(story)` adds `; groups: <the set>`; exit 0, never refused;». In K12, after «no `--group` lists CHK-7, not CHK-5;» insert «`--group Z`, a label no expectation carries -> the `none` line naming `[B, None]`;»
- TR27 New: «a label no expectation carries (`explore`) is passed by none (`context.py` lists only at a `grouped: yes` stage, `run_stage.py` launches only `stage_groups` entries)» -> «a label no expectation carries comes only from a hand-typed `--group` (the session, a performer's own `exit_check.py`): the empty list, each caller's empty line; `run_stage.py` launches only `stage_groups` entries»
- TR7b New: «`grouped: no` none}» -> «`--group Z` the `none` line; `grouped: no` none}»

F3. **`stage_groups` does not say "distinct"** (non-blocking; TR27; one writer, P31; s4). The text says "each `check_group` label of a live expectation, in record order". Read literally, two expectations labelled A give `[A, A, None]`, so A launches twice and two writers write A's `cases`. Fix: «each `check_group` label of a live expectation, in record order» -> «each distinct `check_group` label of a live expectation, in the record order of its first one»; add to K16: «two expectations labelled A -> A once».

F4. **A label with an empty list is silent** (non-blocking; TR27; Continuity). L-191JGZ ruled on `None` only. A label whose expectations have no live check is still in the set, so an empty group launches. The asymmetry is unstated, and K16 has no row for it. Fix: name it either way (the Lead's or the Architect's choice). Proposal: «each distinct label `l` of a live expectation whose `group_checks(story, l)` is not empty ..., then `None` when ...; nothing so -> `[None]`»; K16 «label C on an expectation with no live check -> C absent».

F5. **The label's encoding is open** (non-blocking; TR27; VARIETY; surface: the `check_group` value). The same row writes the literal `none` for kind ("C3-8 or `none`", frame 2a). By analogy, `check_group: none` becomes a label "none" beside `None`, so two groups exist where the frame means one. The empty string `""` and case (`b`/`B`) are the neighbouring forms. Fix: add to TR27 «`check_group` absent, null, empty or `none` -> the one group; labels compared byte for byte»; K16 «`check_group: none` -> in `None`'s list».

F6. **TR32 has no row** (non-blocking; TR32; Q5, a row per behaviour; same class as rereview2 N10). s6 names a `test_run_stage.py` row, but s3 adds no C4-1 key and no passage writes C4-1's test line. Fix: append to TR32 New «K16 (after TC-1a's K15) `stage_groups` `[B, None]` -> two launches up to `parallel_max`, B with `--group B`, the one group with none; `[None]` with no check -> one launch, no `--group`.». New TR34, C4-1 test (Old once in base, in no draft): Old «12 states | frame 2a;» New «12 states | frame 2a; one launch per `stage_groups` entry (K16) | L-190JGZ;». Fix s3.

F7. **J3's words of the join remain and are narrower** (non-blocking; TR29; one form per meaning). After TR29, J3 still reads "the live `checks` rows whose requirement's live expectation names the group in `check_group` (through `record.group_checks` ...)". Those words leave out "or that have no live expectation", which TR27 gives to `None`. Fix: TR29 Old «the live `checks` rows whose requirement's live expectation names the group in `check_group` (none -> the one group, frame 2a)» (once in J3's New; Grep) New «the live `checks` rows of `record.group_checks(story, g)` (C3-1; the one group `None` with no `--group`; frame 2a `check_group`)». Seam: draft 2 TR10's «(C3-1: the frame 2a `check_group` join through the requirement's live expectation; none -> the one group)» (once) -> «(C3-1)», in draft 2's round.

## Seam and class notes

- TR7/TR7b: either order leaves each Old once, but the row order differs. With TR7b first the line reads K10, K11, K12; with TR7 first it reads K12, K10, K11. The Head fixes TR7b first; s19's "(either order holds)" means the Old count only.
- Draft 2 TR8, TR10, TR12 cite `record.group_checks` by name; TR11's «no group label -> `<id>.md`» reads as the `None` group beside labels; no conflict.
- TR32 does not say when the set is read. Proposal: «read at each `next` from the live record; a launched group whose label left the set keeps its journal state» (C4-1 stream; non-blocking).

## Spot-checks

- Check -> one requirement -> one live expectation (frame 2a check `requirement`; "one live each"): the join is single-valued. A check under no live expectation goes to `None`.
- C3-2 K9 is TC-1a's, C3-1 K15 is TC-1a's, C4-1 K15 is TA12's, and C4-1 K16 is free (Grep over specs and drafts).
- The join names in code: Grep `stage_groups|group_checks` over `*.py|*.yaml|*.json` -> `forge/board/plan.json`, `forge/worklist.yaml` (stores). Control `gate-rules\.yaml`, same shape -> 4 files.
- base a99e432d is origin/main: no (origin/main d19be45e, an ancestor).

## Trail

Read: draft 1 whole; frame 2a (expectation, check), section 3 SCOPE, G4.1-G4.5; part3 C3-1, C3-2, C3-3 (CLI, K8, test); part3b C4-1 (Delivers, `waiting`, `open`, keys, test), C4-2 head; TC-1b J3, its test row; TC-1a TA9, TA12; draft 2 grep for the join, TR7, TR8, TR10, TR11, TR12; rereview2 N7, N8, N10; architect queue L-191JGZ; factory/RULES.md headings, Continuity. Anchor counts (cat specs | grep -oF | wc -l): «12 states | frame 2a;» 1; «Stage-4 rules see the exiting group's rows;» 1; «C3-7 rows | C3-7;» 1; the J3 phrase 0 in base (once in J3's New).
