# Re-review: launch-text form spec r1 (t-10212PKP, plan critic; L-415PKP)

Reviewed: the fix diff 60454a77..8c743b80 of forge/specs/20261212-launch-text-form-spec.md (byte-equal to the given lt-r1.diff, `cmp`), against the r0 verdict (forge/specs/reviews/20261212-launch-text-form-review.md), the rulings "Launch-text form spec, after the r0 review" and "Launch-text form spec r1 ... Lead's notes". HEAD moved to cea31241 during the review; the spec and the three card files are unchanged since 8c743b80 (`git diff --stat 8c743b80 HEAD -- <4 files>` empty). Pairs t2, t3, t7, m1, m2, f1-f3 are byte-identical to r0 (line md5 per pair id), as the r1 section says.

## Verdict lines

- F1: fit -- fixed: m7 (C1-8's `PATH` sentence word for word, new anchor, 1 hit), m8 (C4-1 test row), E keys, Q3 and the Contradictions bullet read "m7, m8 write it (ruling Q3)".
- F2: fit -- fixed: t5 names `run_stage.py` C4-1 and `critic.py` C4-2; m10 = the review's c1 word for word (1 hit). C4-2's `note_launch` row has `kind: critic`, its agent and role, and A1 has a `critic` kind, so `FACTORY_KIND`/`FACTORY_AGENT` have values for a critic launch.
- F3: fit -- fixed: m4 splices `turn_cap_arg`; `unknown` -> nothing; m5 K7 and m6 carry the edge; adversarial and axis 8 lines agree. Class: R3.
- F4: fit_with_fixes -- fixed as worded (t1 parenthesis, t8 scope); the designer's "in a performer context" opens a hole (R1).
- F5: fit -- fixed: m3 and m9 match the review's text.
- F6: fit -- fixed: t4 prints the C3-6 `set` command.
- F7: fit -- fixed: t6 `you write as` line, K18 "filled with its env's bytes", t9.
- F8: fit -- fixed: t6 "other than `id`, `name` and `outcome`".
- F9: fit -- fixed: t6 and K18 agree.
- F10: fit -- fixed: m5 K7, m6, adversarial line.
- F11: fit -- fixed: the preamble reads "OLD, one space, x"; the 4 `NEW: OLD + ` pairs (t8, m1, m5, m10) build that way.
- F12: fit -- the review's alternative is taken: gap 20 row, N3 pass and the `for knowledge spec:` line mark the `mock_base` half open, with the knowledge spec's node as the executor. The working-tree knowledge r1 draft still has 0 `mock_base` hits (WIP, not landed; estimate, not verified as its final text).
- F13: fit -- fixed: t5 "an upper bound of RULES' factory-text load".
- addition F6 `--by <agent:role>`: fit -- C3-6 `set <key>[.<field>] --value <v> --source ... --by <agent:role> [--area <name>]` requires `--by`; without it the printed command is refused, against t6's "every tool line is a command the agent can run".
- addition F4 "in a performer context": fit_with_fixes -- R1 (the `cases` context at `tests` loses its rule).
- Lead's note, C4-5 hook-command sentence: fit_with_fixes -- R2 gives the pair (m11 plus m6 widened), tested to apply.
- Lead's note, `--by` of a writer with no launch: fit -- C3-6's to name (K1), not this spec's; R4 keeps its printed form on LAUNCH TEXT's one line.
- tests: fit -- K18 and K7 have one row per behaviour at the `context.py`/`host_adapter` doors; the new edges (stdin+`{prompt}`, `turn_cap_arg` unknown, the `you write as` line) are rows, not pins; expected values come from this spec and C3-6. R1 adds the `cases` context to K18's grouped clause.
- one road (P31): fit_with_fixes -- the launcher road is now one (`run_stage.py`, `critic.py`: env, `PATH`, load lines); R4 for the no-launch `--by` line.
- factory node: fit -- `project differs:` (now with `turn_cap_arg`, `you write as`) and `free agent:` answered in section 1.
- VARIETY: fit -- `turn_cap_arg` `unknown` -> the wall cap alone; a stdin profile with a `{prompt}` -> refused at load naming the field (a profile-load refusal, not a stage stop; the harness stays UNPROVEN -> agent-led path); nothing stops a stage.
- architecture: fit -- AR-3, AR-4, AR-8, AR-11 named; AR-11 now has a reader on both launchers (m2, m10); AR-8 kept for performers, K10 for critics (R1 widens it to every non-critic context).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- r0's F5 and F8 duplications are gone; R3: the C4-5 field list points `turn_cap_arg` at A1 while m4 holds its form. Checked by grepping `turn_cap_arg|configured turn argument` over the card files (3 hits) and the arms/knowledge specs (0).
- CODE QUALITY: none found: no code in this node (docs-only).
- class completeness: walked the launch kinds at a grouped stage (A1: `performer`, `critic`, `cases`; `fix_round`, `explore`, `delivery` sit at `reds`/`report`, not `grouped: yes`) -> R1; the launchers (`run_stage.py`, `critic.py`, C4-13 probe: a marker launch, no role) -> closed; C1-8's two pending sentences (C4-1 `PATH`: m7, m8; C4-5 hook command: R2); `turn_cap_arg`'s readers (C4-5 field list, A1, part4 axis 8) -> R3; `--by` writers with and without a launch -> R4; the C4-5 sentence against C0-4's byte carry -> R5.
- probe: none -- plan gate on a spec fix round, no code.
- overall: fit_with_fixes -- F1-F13 closed; both builds PASS, HEAD FAILs. The fixes R1-R4 are text the Lead pastes or the next round writes, none blocking: R1 and R2 are tested to apply with witness PASS on both builds; R5 is a proposed node on L-428PKP.

## Findings

R1 (blocks: no; fix before landing). The new t1 scope "in a performer context (a critic context keeps C4-2 K10 ...)" and t8 "a performer context's `checks` section" name two kinds. `tests` also runs A1 kind `cases` (stage `tests`, `FACTORY_KIND=cases`, launched by `run_stage.py`), and K18 tests "a `cases` launch". r0 covered that context by "another group's live checks go by reference"; r1 leaves it with no rule. Scenario: the case author for group A, with B holding live CHK-5. Nothing says whether CHK-5 is printed by reference, whole, or not at all. If a builder prints it whole, the case author sees B's check as hers to write cases for. The same narrowing appears in section 1 AR-8, gap 10 and Q4. Fix (spec, lines t1, t8, t9, E, section 1 AR-8, gap 10 row, Q4):
- t1 NEW and its E key: OLD `in a performer context (a critic context keeps C4-2 K10` NEW `in every context but a critic's (a critic context keeps C4-2 K10`
- t8 NEW and its E key: OLD ``at a grouped stage a performer context's `checks` section`` NEW ``at a grouped stage every non-critic context's `checks` section``
- t9 NEW: OLD ``a performer's grouped `checks` once`` NEW ``a grouped `checks` once outside a critic context``
- prose (AR-8 line, gap 10 row, Q4 (a)): "in a performer context" -> "in every context but a critic's".

R2 (blocks: no -- the Lead's notes give it to the next round; the pair is given here). C1-8's C4-5 sentence is not in part3b (0 hits), but its anchor is: `` `register --print` (the registration fragment;`` hits 1 at HEAD and on the knowledge build. Section 4 still reads "its C4-5 hook-command sentence ... for the Lead to route", which is a line passed on to someone. Fix: add the pair (C1-8 text word for word), widen m6, add C4-14 to the DoD's refs list, change section 4's clause to "written by m11, m6", and add two E keys under part3b: "each hook command is the profile's `command_root`", "hook commands {claude-code: the printed command is".
- m11 part3b C4-5 Delivers `register --print` (C1-8's hook-command sentence). OLD `` `register --print` (the registration fragment;`` NEW: OLD + ``each hook command is the profile's `command_root` (claude-code: `$CLAUDE_PROJECT_DIR`, the harness's project variable) plus the installed executable's path relative to the project root (C4-15 `Command`): it starts from any working folder, and a clone's copy runs the clone's package; an empty `command_root`: the absolute path, written at each install (C4-14), never in a record; a closed-list character refused (C4-15); and its subcommand, in the host's form;``
- m6 NEW tail: OLD ``(K7) | W-514PKP, L-415PKP.`` (inside m6's NEW) NEW ``(K7) | W-514PKP, L-415PKP; hook commands {claude-code: the printed command is `"$CLAUDE_PROJECT_DIR/` plus the installed executable's relative path, the same bytes from a second checkout place, started by a hook fired from `proj/src`; an empty `command_root`: the quoted absolute path} | C1-8.``
On the build the text reads "...in the host's form; placed by the person, or written by `register --write` ...", so the sentence stays the fragment's. The arms r2 (HEAD) has no pair whose OLD holds "the registration fragment;" (grep 0).

R3 (blocks: no). The C4-5 field list says "the fields other cards read, each defined there: ... `turn_cap_arg` (A1)". After m4, A1 holds only "the host's configured turn argument", and the argv form lives in `launch_line`, which comes before it on the same line (offsets 4148 vs 5726). A host_adapter builder sent to A1 finds no form. Fix pair: m12 part3b C4-5 field list. OLD `` `turn_cap_arg` (A1),`` (1 hit, both builds) NEW `` `turn_cap_arg` (A1 reads it; its argv form: `launch_line` above),``; E present the same.

R4 (blocks: no). t6's `you write as` line is "In a launch" only. `--free` and the brief print the same `set`/`add ... --by <agent:role>` lines with no value; the Lead's note leaves that value to C3-6 (K1). If C3-6 names it in some other form, that makes a second printer for one fact. Fix: section 1 `for knowledge spec:` gains "(3) the `--by` value of a writer with no launch, once C3-6 names it, prints as LAUNCH TEXT's `you write as: <value>` line (one form for every context, K18)".

R5 (blocks: no; proposed node). m11 states "a clone's copy runs the clone's package". C0-4 (arms r2, ruling F1) carries the source's `register --print` bytes into the clone. With claude-code's `$CLAUDE_PROJECT_DIR` that holds. With an empty `command_root` (an assembled profile), the carried bytes hold the source's absolute path, so the clone's hooks run the source's package. Proposed node on L-428PKP (C0-4 arms card), owner: the Lead's designer for that card: "an empty `command_root`: the clone's entry and hook lines are the clone's own `register --print` output, never the source's bytes".

## Seam and class notes

- K1: the knowledge spec r0 (60454a77) applies first (33), then 22 pairs; no OLD overlap. The knowledge spec at HEAD is a fix round in flight, so it was not stacked.
- K2: the arms r2 b1 (C4-1 causes clause) and b2 (C4-7) are disjoint from m1-m12.
- m10 is the only C4-2 pair in the wave (the Lead's check, quoted in the rulings; not re-run).
- The spec is 45,214 B, over the 40,000 B draft cap; the rulings accept it whole, with r1 as its own delta.

## Spot-checks

- `grep -cF` of the anchor `` `register --print` (the registration fragment;`` in part3b: 1 at HEAD; control: m4's OLD 1 in the same file.
- `turn_cap_arg` field-list OLD: 1 on the HEAD build and on the stacked build.
- A1 `launches.yaml` kinds read: `performer`, `critic`, `fix_round`, `explore`, `delivery`, `cases` (stage `tests`, `before: performer`, launched by `run_stage.py`).
- part3 "performer launch" means kind `performer` (K17: "a performer launch of `tests` group A -> one `launches` row `kind: performer`"), so `cases` is not one.

## Trail

- Read: the spec r1 whole; the r0 review; the rulings' three r0-review sections and the Lead's r1 notes; part2 C1-8 amends line; part3b C4-1 env, C4-2 critic launch, K10 (keys and test row), C4-5 Delivers, field list and test row, C4-15 `Command`; part3 C3-6 `set`/`add` forms, "performer launch" uses; part4 A1 kinds and turn line; lt/apply.py, kn/apply.py, witness.py.
- Builds (scratchpad t-10212PKP-1): `tree` = `git archive HEAD` + lt/apply.py -> t1..f3 "OLD 1 NEW before 0" each, "applied 22", rc 0; `stack` = HEAD + the knowledge spec from 60454a77 + kn/apply.py ("applied 33") + lt/apply.py -> "applied 22", rc 0.
- Witness: `witness.py tree <spec>` -> `PASS`; `witness.py stack <spec>` -> `PASS`; the knowledge witness on stack -> `PASS`; `witness.py <repo> <spec>` -> rc 1, 55 lines, last "...still there '`exit` (rule ids; due from the first, 2c),'".
- `refs.py --root stack check` -> `refs: green` (legacy rows not judged: no git there).
- Fix test: addpair.py + addfix.py (R1, R2, R3) on a spec copy; t3 (HEAD) and s3 (knowledge-stacked) -> m6, m11, m12, t1 "OLD 1 NEW before 0", "applied 24", witness `PASS` on both.
