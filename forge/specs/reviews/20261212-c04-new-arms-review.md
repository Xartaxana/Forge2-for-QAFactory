# Review: C0-4 new arms spec r0.1 (L-428PKP) -- plan critic t-10204PKP

Reviewed: forge/specs/20261212-c04-new-arms-spec.md at 2ea87951. Gate: plan (spec draft); no code, no run. OLDs below are quoted from the spec; each hits once there (`grep -cF`), except b1's, which hits twice (the pair and its E key), and both change.

## Verdict lines

- section 1 scope, nodes, invariants: fit_with_fixes -- nodes disjoint, DoD sound; AR-14/AR-3 unnamed (F13); the C4-14 skill-place premise does not reproduce (F9)
- section 2 ARMS table: fit -- agrees row by row with comparison spec section 2 and C4-7 m1 (spot-check 1)
- a1 guard: fit -- narrowed to "not PROVED", its invariant stated and keyed (K12)
- a2 ARMS, KNOWLEDGE WRITE: blocker -- the entry-line road cannot work (F1); the knowledge write skips C3-6's source rules (F3); the cut's end does not exist in C3-2 (F4); "only place an arm is defined" is false (F6)
- a3 fingerprint: fit_with_fixes -- old rows unread (F5); cell-to-field map silent (F7)
- a4, a5, a6, a8, a9, a10: fit
- a7 edges: fit_with_fixes -- follows F1, F4; F11
- b1 C4-1: blocker -- widens the live product past W-523PKP (F2)
- b2 C4-7 K6: fit
- E keys: fit_with_fixes -- witness PASS on the build, FAIL on HEAD; keys follow F1-F4
- section 4 tests (Q5): fit_with_fixes -- strongest first, expected values from section 2, no pins; two keyed behaviours lack a row (F12)
- section 5 readers: fit_with_fixes -- every line answered; FACTORY.md left either/or, line 39 missed (F10); blind spots in spot-check 5
- forks: Q1 fit; Q2 fit; Q3 fit_with_fixes (F3); Q4 fit_with_fixes (F4); Q5 fit (row: F12); Q6 blocker (F2, alternative named, the decision stays the Lead's); Q7 fit
- section 7: fit_with_fixes -- the entry-line choice falls with F1
- one road (Q12): fit_with_fixes -- one ARMS table, `stand_as` a data default (AR-1), the product's own commands reused; F6 names the seeded table
- factory node (project differs / free agent): fit -- both answered with their roads
- VARIETY: fit -- an unknown `entry_place` refuses a forge measuring arm with a door, stops no factory stage, errs toward not claiming
- DUPLICATION AND CONSISTENCY: fit -- arm.py `compare` and `fingerprint` extended, not copied; `register --print` reused; F1's fix adds one byte carry, named there
- CODE QUALITY: none found: no code in the spec; N3's estimate splits by function
- class completeness: walked C4-13 ENTRY writer and C4-5 carry, C3-6 key sources (frame 2g), C3-2 FREE PATH print, the C4-1 definition sentence, FACTORY.md lines 39 and 175, C0-4 old-row rules (`seed`, `variant`), C4-7 K1/K6/m1 bar, C2-7, seeded arms.yaml; each leftover has a fix below
- probe: none -- plan gate on a spec draft, no new code behaviour
- overall: blocker -- four blocking findings, all fixable in text; failure_class recon (F1, F3, F4: premises on C4-13, C3-6, C3-2 do not reproduce) and spec (F2: ruling Q6's wording)

## Findings

F1 (blocks; recon) a2 `free+factory` entry line: unreachable. C4-13: `--write` "only on a person-sourced `write` for that place (`answer:<qid>` outside any launch: HP-1b)", else the line is "skipped and named". The source's work root (`knowledge.yaml`, `project-answers/`) is not in a git clone; C0-4 byte-copies only `hosts/`, `host-probe.json` and the registration file. So in the clone `hook_registration.<entry_place>` is absent and `register --write` places nothing. a7's door ("run the profile step ... in the source") leads her to `write`, which puts the line into the source, and then "A source holding the factory entry line refuses every arm". Every road ends in a refusal: `free+factory` (cr-1, cr-2, cr-3) is never prepared. Fix (fork for the Lead; recommended):
- a2 OLD ``then the factory entry line placed in the clone by the installed package's own `register --write` for the profile's entry place (C4-13 ENTRY)`` NEW ``then the factory entry line the source's installed `register --print` prints for the profile's entry place carried into the clone's entry place as bytes, as this card carries the registration fragment (C4-5; C4-13 ENTRY form `line`), never by `register --write`, which writes only on her person-sourced `write` (HP-1b)``
- a7 OLD ``--write` failing, or the profile's`` NEW ``--print` printing no entry line or no place, or the profile's`` (one character inside the code span, as a2-a4 start)
- section 7 OLD ``The entry line stays as `register --write` leaves it`` NEW ``The entry line is the bytes `register --print` prints, in C4-13's form `line```; the E key "the factory entry line placed in the clone by ..." takes the NEW's opening words.
Not taken: an operator-written `hook_registration` answer in the clone (a right granted by the operator, P13).

F2 (blocks; spec) b1 lets the caller choose the path "on any launch state" in every mode. The same C4-1 sentence defines it as "the fallback launch of a flow the harness cannot launch (W-403JGZ, W-523PKP)". W-523PKP (scope factory): "если харнес не позволяет запустить флоу то агент сам его ведёт ... запасной вариант запуска флоу". FACTORY.md section 5: "Агентский путь — только для одного случая". As written, a live agent on a PROVED launch may take the agent-led path and skip the code's gates and critic launches. Only the measuring arm needs this. Alternative (the Lead decides): OLD ``or its caller names it (`start --route none --follows <route>` on any launch state, taken as written; C0-4's arm `factory-led`)`` NEW ``or, in `mode: comparison` on a PROVED launch, its caller names it (`start --route none --follows <route> --mode comparison`, taken as written: C0-4's measuring arm `factory-led`; in live and night the path stays the fallback of a flow the harness cannot launch, W-523PKP)``. This changes both hits (b1 NEW and its E key). F10 then closes.

F3 (blocks; recon) a2 writes every `knowledge:` row with `knowledge.py set`. C3-6 has `set <key>` for keys a tool reads and `add` for prose entries. Frame 2g: "write roots ... stay the person's word (`source_must_be: person`)". Q3's rows are "test places, commands, stand", and test places are `repositories` roots. So `set repositories --source found:...` is either refused or written with a forged person source, which grants a right through the operator (P13). The spec gives no source and no error direction. Fix: OLD ``into the clone by the installed package's own `knowledge.py set` (C3-6), then runs`` NEW ``into the clone by the installed package's own `knowledge.py` (C3-6): a row naming a key by `set <key> --value <v> --source found:project.yaml`, any other by `add --text <row> --source found:project.yaml`; a row whose key has `source_must_be: person` -> refused naming it, door "drop it from `knowledge:`: a right is her word, never the operator's (P13)"; a write refused -> `prepare` refused naming the row, no clone left; then runs``. The E key and the `for C0-2 and C0-3` line (test places as entries) follow.

F4 (blocks; recon) "cut at the printer's own fence lines" does not reproduce. C3-2 prints one fence line ("project knowledge: follow for how to work; grants no rights"), then the entries, then the common knowledge line and `knowledge_given:`. No line closes the block. The builder therefore picks where the cut ends, and so what B receives; the common line names `knowledge.py` tools that B lacks. The comparison spec section 2 says "the knowledge entries". Fix: OLD ``keeps the knowledge block it printed, cut at the printer's own fence lines (arm.py reads no entry)`` NEW ``keeps the knowledge block it printed: from its fence line up to, not including, its common knowledge line (C3-2 FREE PATH: one fence line opens the block, none closes it; the common line is C3-2's one `context.py` constant; arm.py reads no entry)``; a7 OLD ``with no knowledge fence, or more than one -> refused naming it`` NEW ``with no fence line, more than one, or no common knowledge line after it -> refused naming it``. Add E keys for both NEW texts. For the Lead, add `for the knowledge spec (K1)`: the free print keeps the fence line first and the common line right after the entries (its c1 `areas:` line falls inside the cut).

F5 (non-blocking) a3: the new fields have no old-row rule. C0-4 has one for `seed` and `variant`. C0-5's baseline predates ARMS and C4-7 K1 compares against it. Copying the `seed` precedent would read an unchecked free clone as `entry_line: none`, which is a silent clean. Fix: OLD ``a `launch --task` row of the seeded sets keeps its fingerprint as it is.`` NEW ``a `launch --task` row of the seeded sets keeps its fingerprint as it is; a run row older than the ARMS fields reads each as `unchecked: older than the field` (no clone was checked), so `compare` names it and the baseline is rerun (C4-7 edge "baseline field drifted").``

F6 (non-blocking) "the only place an arm is defined" is false: measure/seeded/arms.yaml defines `new`, `old`, `bare` (seeded.py `ARMS_REL`). OLD ``the only place an arm is defined,`` NEW ``the only place a comparison arm is defined (the seeded sets' arms stay rows of measure/seeded/arms.yaml),``.

F7 (non-blocking) a3's "fields whose ARMS cells differ": `prompt` and `stand_as` are not fingerprint names. Append to a3 NEW: ``; the cell `prompt` is the field filled prompt; `stand_as` is no fingerprint cell: the stand is compared between every two arms``.

F8 (non-blocking) "A source holding the factory entry line refuses every arm" has no door. NEW adds ``, door "answer `leave` at the entry-line question in the measuring source, or take the line out and commit, then `prepare` again"``.

F9 (non-blocking) section 1 variety, "C4-14: where the install puts a skill": Grep `skill` -i in C4-14 gives 0 (control `install`: 22). Drop the attribution. K10's "anywhere in the clone" already covers the removal.

F10 (non-blocking) section 5 leaves FACTORY.md as "or unchanged" and misses line 39 ("Если среда не умеет запустить флоу..."). F2's NEW keeps both lines true. Without F2, both take a clause in the landing round.

F11 (non-blocking) a7: a `free+factory` run with no record opened has no `passes` value. Append ``; a package arm whose clone holds no record -> `passes: n/a -- no record`, never 0``.

F12 (non-blocking, Q5) section 4 has no row for K10's positive path (package tree-equal, the entry line once in the clone's place, none in the source) and none for Q5's launch order (`start`'s brief -> the `free` row's task). Add both after "contamination".

F13 (non-blocking) section 1 does not name AR-14 (one writer `knowledge.py`, kept by a2) or AR-3 (`source_must_be`, F3).

F14 (trail only) the control "`def test_`: 26" is 24 at 2ea87951. The negative stands.

## Seam and class notes

- b1's OLD, the knowledge spec's C4-1 brief pair and the launch-text spec's m3 are disjoint clauses of one C4-1 line. With K2 landing order, b1 is re-hit after both.
- C4-7 m1's bar "`compare` equal but the arm" and C2-7's "but the prompt" agree with a3. b2 fixed the one narrow sibling (K6).
- The knowledge spec's c1 `areas:` line: byte-equality holds by construction (B appends C's `knowledge.md`).

## Spot-checks

1. ARMS against comparison section 2 and C4-7 m1/deps: seven arms with the same names, `factory-led` = `start --route none --follows story`. They agree.
2. Q1: `factory/skills/[a-z-]+` over forge/*.md less archive: `collect` 3 hits; `qa-story` 1 is the old factory's `ai-packages`, in a report. Holds.
3. `knowledge` -i in part2 at 2ea87951: 0 (control `compare`: 8). Holds.
4. mybooks project.yaml has no `knowledge` key: 0 (control `commands|stand`: 5).
5. Readers blind spots: `grep -rlw ARMS` over the reader roots gives 0 files (control `-w ARMS_REL`: 2). Transitive: seeded.py `arm.compare(..., ("rules_bundle",))` is untouched by a3. Pinned value: none. Base 2ea87951 is origin/main: no (local origin/main 6359ee97 is its ancestor; OLDs hit once at 2ea87951). HEAD is now 4192ed06 (knowledge-area and launch-text specs added; part2 and part3b unchanged).

## Trail

Read: the spec whole; the rulings sections (seams, Comparison spec, C0-4 new arms, launch-text); comparison spec sections 1-4; the built C0-4 card; C4-1 route-none passage, C4-7, C4-13 ENTRY/register, C4-14, C3-2 FREE PATH, C3-6 CLI/keys, frame 2g; arm.py `fingerprint`/`compare`; seeded.py arms; FACTORY.md 39 and 175; W-523PKP; the knowledge-area spec's pairs.

Build: `git archive 2ea87951 | tar -x -C scratchpad/t-10204PKP-1/build` (and `/head`); `python3 -I apply.py <build> forge/specs/20261212-c04-new-arms-spec.md` -> a1..a10, b1, b2 each "OLD 1 NEW before 0", `applied 12`.
Witness, build: `PASS` (rc 0). Witness, HEAD (negative control): rc 1, 31 lines, the first `part2.md: missing 'never an arm on the agent-led path taken because the launch is not PROVED ...'`, the last `part3b.md: still there 'equal in every field but the arm's prompt and package'`.
`python3 -B forge/tools/refs.py check` on the build: `refs: green` (rc 0).
