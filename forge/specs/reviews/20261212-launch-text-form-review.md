# Review: launch-text form spec r0 (t-10205PKP, plan critic; L-415PKP)

Reviewed: forge/specs/20261212-launch-text-form-spec.md r0 against the Lead's rulings (Q1-Q11 all (a), K1, K2, pair form), the pointer spec F7, the hand walk section 3, the frame, part3, part3b, part4 A1, factory/RULES.md. Base: HEAD bf65d27d; origin/main is an ancestor of HEAD and the three card files are byte-equal there (`git diff --stat origin/main HEAD -- <3 files>` empty).

## Verdict lines

- section 1 scope, nodes, invariants: fit_with_fixes -- N1-N3 disjoint; the C1-8 `PATH` sentence (Q3) has no pair (F1); the launcher road misses `critic.py` (F2).
- section 2 gap table: fit_with_fixes -- 7, 10, 13, 14, 15, 16, 17 closed; 9 closed only with F1; 18 closed only with F2, F3; 20 closed but its `mock_base` half has no executor (F12).
- section 3 card edits: blocker -- 18 pairs apply (OLD 1, NEW-before 0 each); F1, F3, F4 block.
- section E: fit_with_fixes -- PASS on the stacked build, FAIL on HEAD (38 lines); no key for the C1-8 sentence (F1).
- section 4 readers: fit -- reproduced: the arms spec's b1, b2 OLDs still hit once on the stacked build; stale-base blind spot answered above.
- sections 5, 6: fit_with_fixes -- forks carry the ruled (a); Q3 text still says "the Lead applies" (F1); preamble lacks "one space" (F11).
- Q1 fit -- m1-m6, f1-f3 owned by the ruling; m3's OLD re-hits once after the knowledge spec.
- Q2 fit -- constants quoted in C3-2, one home.
- Q3 blocker -- F1.
- Q4 fit_with_fixes -- t1 contradicts C4-2 K10 for the G4 critic context (F4).
- Q5 fit -- 2c `when` holds `exit|after_critic` (frame 2c fields line); the C3-2 table column already reads `exit / after_critic`.
- Q6 fit -- seven table ids, seven names.
- Q7 fit_with_fixes -- F10.
- Q8 fit_with_fixes -- the value form is defined; the agent is never told it (F7); `critic.py` outside (F2).
- Q9 fit -- C3-6 `readers` cells name `context.py` or `every tool` on the build (work_root, commands, docs_place, evidence_place, stand, raise_permission, accept_target, doc_language).
- Q10 fit_with_fixes -- F9.
- Q11 fit_with_fixes -- F13 (non-blocking).
- tests: fit_with_fixes -- K18 and K7 are one row per behaviour at the `context.py`/`host_adapter` doors; no pins; expected values from this spec and C3-6/C3-7; K18 contradicts C4-2 K10 (F4); K7 lacks the `stdin`+`{prompt}` edge (F10).
- one road (P31): blocker -- F2: env, `PATH` and load-line journaling bound to `run_stage.py` only.
- factory node: fit -- `project differs:` and `free agent:` answered in section 1.
- VARIETY: fit -- unknown key value -> `unreadable`, launch goes on; no VCS -> `change: unknown`; unknown harness -> UNPROVEN -> agent-led path; nothing stops a stage.
- architecture: fit_with_fixes -- AR-3, AR-4, AR-8, AR-11 named; AR-11's producer (`context.py` stdout) has no reader for a critic launch (F2).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- m3 restates the brief's tool-lines item (F5); t6 stage row repeats `id`/`name`/`outcome` (F8).
- CODE QUALITY: none found: no code in this node (docs-only).
- class completeness: walked the launchers (`run_stage.py` C4-1, `critic.py` C4-2, `arm.py` C0-4: forge-side, uses `run_stage`), the contexts K18 names (group, relaunch, critic, `--free`, brief), the `--by` writers (`record.py add`, `knowledge.py set`, `add`), C1-8's two pending sentences (C4-1 here; the C4-5 hook-command sentence also 0 hits in part3b: analog, file forge/specs/20261125-forge2-light-factory-spec-part3b.md C4-5, outside the F7 gaps -- for the Lead to route).
- probe: none -- plan gate on a spec draft, no code.
- overall: blocker -- failure_class spec (F1: the ruled verbatim road for C1-8 misses its anchor at HEAD) and recon (F3: a premise that does not reproduce); F2, F4 block on substance; all fixes are text in the three owned files plus one C4-2 pair the Lead rules on.

## Findings

F1 (blocks; spec). Q3's ruling: "the builder writes it from part2 C1-8 verbatim". C1-8's anchor "counted by this code and written on its `launch` event, frame 2f)" hits 0 in part3b at HEAD (the text reads "frame 2f; `FACTORY_KIND`: ..."), so a verbatim builder stops; no pair, no E key, no DoD line carries it, and f1 and t6 rest on it ("C1-8 puts the executable first on a launch's `PATH`"): a witness PASS with the sentence absent leaves every launched `factory <tool>` line unrunnable. Fix -- add (both OLDs: `grep -cF` 1 at HEAD and on the stacked build):
- m7 part3b C4-1. OLD ``the write scope by kind: A12) -> journal event`` NEW ``the write scope by kind: A12) and the folder of the running executable (the resolver's `Executable`, C4-15: links resolved; absolute in the launch env only, never stored or printed) first on `PATH`, so a launched role runs `factory <tool>` (C1-8) -> journal event``
- m8 part3b C4-1 test. OLD ``(K22) | W-482XPQ, frame 2c TRAVEL.`` NEW ``(K22) | W-482XPQ, frame 2c TRAVEL; the launch env's `PATH` starts with the running executable's folder | C1-8.``
- E part3b present + "first on `PATH`, so a launched role runs `factory <tool>`", "the launch env's `PATH` starts with"; Q3 (a) and the Contradictions bullet: "the Lead applies" -> "m7, m8 write it (ruling Q3)".

F2 (blocks; one road). m1 (`FACTORY_AGENT`, `role`), t5/m2 (load lines journaled "by C4-1") and m7 bind only `run_stage.py`'s launches. `critic.py` launches on its own road: C4-2 "fresh launch via `host_adapter` with the launch env marking a critic launch (N6)", its own `launches` row "its agent, role", its context through `context.py`. Scenario: a G4 critic launch prints `start_load_bytes` (K18 requires it for "a critic context"), no card journals it, and its `by` has no defined agent value. Fix: t5 NEW "C4-1 journals both on the launch's journal event (AR-11)" -> "the launching code journals both on the launch's journal event (`run_stage.py`, C4-1; `critic.py`, C4-2; AR-11)"; and a pair (owns past Q1: the Lead's ruling) c1 part3b C4-2. OLD ``fresh launch via `host_adapter` with the launch env marking a critic launch (N6)`` (1 hit) NEW: OLD + ``(the env, `FACTORY_AGENT` and `PATH` as C4-1 gives them, and `context.py`'s load lines journaled on its launch event; C3-2 LAUNCH TEXT)``.

F3 (blocks; recon). m4: "`{turn_cap}` (A1's `turn_cap_arg`, empty when `unknown`)". A1 defines no `turn_cap_arg` (grep over the cards: 2 hits, both field lists; A1 says "the host's configured turn argument"). With the argv a list of strings, `["claude","-p","--max-turns","{turn_cap}"]` and `unknown` gives `--max-turns ""`: the harness rejects the argument and every launch on that profile errors. Fix m4 NEW: ``{turn_cap}` (A1's `turn_cap_arg`, empty when `unknown`)`` -> ``{turn_cap}` standing alone as an element: the profile's `turn_cap_arg`, a list of argv elements with `{n}` for A1's turn cap (claude-code: `--max-turns`, `{n}`), spliced there; `unknown` -> nothing spliced, A1's wall cap alone``; K7 gains "`turn_cap_arg` `unknown` -> no element, no empty argument".

F4 (blocks). t1 and t8: at a grouped stage "another group's live checks go by reference"; t8 lists "a critic context" and its grouped clause is unscoped. C4-2 K10: "a G4 critic context holds the group's live `checks` rows ... another group's checks are absent". A G4 critic context of group A with B's CHK-5: K18 wants CHK-5 by id with the read line, K10 wants it absent. One of the two tests fails whatever is built. Fix: t1 NEW append "(a critic context keeps C4-2 K10: the group's list alone)"; t8 "at a grouped stage the `checks` section" -> "at a grouped stage a performer context's `checks` section".

F5 (no). m3 adds "its tool lines too, the `factory =` line first" after the caps clause. The brief already lists "the tool command lines (AR-8; ...)" earlier in the same sentence, so the text now names them twice and puts `factory =` "first" after them. Fix: m3 NEW ``the applicable caps and the write scope (by C3-2 LAUNCH TEXT's printers, as every context prints them),``; m9 OLD ``the tool command lines (AR-8; `knowledge.py` and `collect.py path` among them as C3-2 gives them)`` (1 hit) NEW ``the tool command lines (AR-8; C3-2 LAUNCH TEXT's form, the `factory =` line first; `knowledge.py` and `collect.py path` among them as C3-2 gives them)``.

F6 (no). t4 prints "a change you find: set `change_ref` with `--source found:<how>`" with no command, against t6's "every tool line is a command the agent can run". Fix: -> "a change you find: `knowledge.py set change_ref --value <ref> --source found:<how>`" (C3-6 `set` form; printed `factory knowledge set` by f1).

F7 (no). `record.py add` and `knowledge.py set` take `--by <agent:role>`. m1 makes the value `<attempt>:<kind>`, but no LAUNCH TEXT line prints it, so an agent types `--by automator`, and the joins through `record.launched` miss its rows. Fix: t6 add "In a launch, `you write as: <FACTORY_AGENT>:<FACTORY_KIND>` (every `--by`)" before the tool lines; K18 adds it.

F8 (no). t6 "per frame 2b field the row holds" includes `id`, `name`, `outcome`, already printed by the stage line and the goal header. Fix: "per frame 2b field the row holds other than `id`, `name` and `outcome`".

F9 (no). K18 expects "a `report` context -> `report` and the `manual_pass_report` destination (K11)", but t6 gives that line no form. Fix: t6 "(`evidence`: its destination alone)" -> "(`evidence`, and `manual_pass_report` in a `report` context: its destination alone)".

F10 (no). m4/m5: `prompt_via: stdin` with a `{prompt}` in the template is not ruled, and the spec's error direction allows no silent default. Fix: m5 K7 append "; `stdin` with a `{prompt}` -> refused at load naming the field".

F11 (no). Section 3 preamble: "("OLD + x" keeps OLD and appends x)" -> "("NEW: OLD + x" is OLD, one space, x; ruling)". All 3 such pairs read right on the build: t8 "printed. K18", m5 "allowed. K7", m1 "`launches.yaml`; `FACTORY_AGENT`". The 2 "this bullet, then that line" pairs (t6, t7) do too.

F12 (no; residual). Gap 20's `mock_base` half rests on a `for knowledge spec:` line. The knowledge spec r0 holds no `mock_base` (grep 0; control: `area` hits in the same file). Proposed: the Lead puts "C3-6 `mock_base` row gains reader `context.py`" into the knowledge spec's r1 fix round (K1 owner). Otherwise the gap table marks gap 20's half open with that node.

F13 (no). t5 sets n to the context file's bytes. RULES (A factory role gets only the tools...) sums "the factory's own texts", and "a project's own texts stand outside the sum", yet the file carries the project's rows and entries. Proposed (decision is the Lead's, Q11 ruled): t5 append "(the project's rows and entries inside: an upper bound of RULES' factory-text load)".

## Seam and class notes

- K1: t2 stops before the fenced block, and the knowledge spec's c1-c5 and b1-b2 apply first with no overlap: 33 + 18 pairs apply, and both witnesses PASS.
- K2: lt alone on HEAD was not tried; the order kn -> lt was built as dispatched.
- C0-4 arms spec: its b1 and b2 OLDs hit once on the stacked build.
- t5 settles that C4-1 reads `knowledge_given:` from the context file, never stdout.

## Spot-checks

- 2c `when` (`exit|after_critic|critic|stop|ci`): frame fields line, read. Frame 2a `by` = `<agent>:<role>` "as the launch's env and line give them": read. C3-6 `set ... --by <agent:role>`: read. C3-7 `writes: [cases, bugs, report]`: read. A10 `person_outside_roots`: 4 hits in part3.
- factory texts with `<tool>.py`: `grep -rnoiE '\b[a-z_]+\.py\b' factory/` -> RULES.md (not printed), secret-patterns.yaml pattern names, and craft product file names. assignments.yaml has none. This reproduces the spec's claim.
- refs positive control: a copy of the build with `C9-77` and `L-99999QQQ` appended -> `refs: red, 1 findings`. A bogus spec path alone stayed green, because spec paths are not in the scan classes.

## Trail

- Read: the spec; rulings (seams, launch-text, knowledge, C0-4); hand walk section 3; pointer F7; C1-8 amends; C3-2, C3-6 table, C3-7 head; C4-1 chain/env/brief, C4-2 K10, C4-5 profile; A1 turn text; RULES start load; witness.py, lt/apply.py, refs.py head.
- Build: `git archive HEAD | tar -x -C .../t-10205PKP-1/tree`; `kn/apply.py` -> "applied 33"; `lt/apply.py` -> t1..f3 "OLD 1 NEW before 0" each, "applied 18".
- `witness.py <tree> <abs>/knowledge-area-spec.md` -> `PASS` rc 0; `witness.py <tree> <abs>/launch-text-form-spec.md` -> `PASS` rc 0; `witness.py <repo> <abs>/launch-text-form-spec.md` -> 38 lines (missing/still there over all three files), rc 1.
- `python -B forge/tools/refs.py --root <tree> check` -> `refs: green` ("legacy rows not judged against a base": the tree has no git); repo HEAD -> `refs: green`.
- `diff --stat` repo specs vs tree specs: the three card files only, 38+/32-. CR 0, non-ASCII delta 0 in all three; the spec: 0 non-ASCII, 0 CR, 33954 B.
