# Re-review: C0-4 new arms spec r1 (L-428PKP) -- plan critic t-10210PKP

Reviewed: the fix diff f1ada9d5..e3f9465f of forge/specs/20261212-c04-new-arms-spec.md against the r0.1 verdict (forge/specs/reviews/20261212-c04-new-arms-review.md) and the rulings section "C0-4 new arms spec, after the r0.1 review". Gate: plan re-review; unchanged r0.1 text is not re-judged. OLDs below are quoted from the r1 spec and hit once there.

## Verdict lines

- F1 (entry line by `register --print` bytes): fit -- fixed in a2, a7, a10, section 1 P31 line, section 7, E (present key "then the factory entry line the source's installed `register --print` prints ...", gone "own `register --write`"); the Lead's ruling F1 held; premise re-read (spot-check 1)
- F2 (chosen cause only in `mode: comparison` on a PROVED launch): fit_with_fixes -- b1 NEW is the review's alternative plus a needed `chosen by the caller` reason; E present and gone `on any launch state`; ruling F2 held; residual R2
- F3 (knowledge write by C3-6's own source rules): blocker -- fixed as written, but the written fix (the r0.1 review's own text) splits rows into `set` and `add`, and `set` rows never reach the cut (R1)
- F4 (the cut's end): fit -- a2, a7, `for the knowledge spec (K1)`, section 4 cut row, E; the knowledge spec's c1 keeps the order (spot-check 3)
- F5 (old-row rule): fit -- a3 NEW, with addition (2)
- F6 (only place a comparison arm is defined): fit -- a2 NEW, E key
- F7 (cell-to-field map): fit -- a3 end and section 2's header line
- F8 (door on the contaminated source): fit -- a2 NEW, E key
- F9 (C4-14 skill-place attribution): fit -- dropped from section 1; C4-14 now appears only as the install dependency
- F10 (FACTORY.md readers): fit_with_fixes -- section 2 paragraph (line 39 of FACTORY.md) and section 5 named; the neighbour paragraph "Агентский путь" of section 2 is not answered (R3)
- F11 (`passes: n/a -- no record`): fit -- a7 end, E key
- F12 (two test rows): fit -- section 4 positive-path and launch-order rows
- F13 (AR-14, AR-3 named): fit -- section 1 invariants
- F14 (control count): fit -- 24, measured below
- addition (1) C3-6 `--by`/`--applies`/`--scope` left to C3-6: blocker, bound to R1 -- C3-6 owns the flag NAMES, but the VALUES are arm.py's and the spec leaves them unset; `add` cannot run without `--applies` and `--scope`, and `--by <agent:role>` has no operator form in C3-6
- addition (2) `launch --task` rows excepted from F5: fit -- seeded.py `matches()` and `arm.compare(..., ("rules_bundle",))` keep comparing seeded rows with no ARMS fields; C0-5 rows come from C0-4's own `launch`, not `launch --task`, so the exception does not swallow the baseline
- addition (3) `knowledge: []` with no fence takes the empty block: fit -- agrees with C3-2 ("No `knowledge.yaml` -> `knowledge_given: []` and the common line"); its twin (a non-empty `knowledge:` whose rows all went by `set`, so no entry and maybe no fence) is refused for no fault today; R1 (a) removes that case
- designer's similar line (a `start --route none --follows` call on a PROVED launch in live or night has no cause): inside this spec's scope -- b1 rewrites that very sentence and section 1 claims an outcome for it; fix of this round (R2), not a sibling node
- Lead's rulings F1, F2: held (above)
- scratch build and witness: fit -- applied 12, witness PASS on the build, FAIL on HEAD (40 lines), refs green
- tests (Q5, section 4): fit_with_fixes -- F12's rows added, expected values from section 2; the P13 row and the defaults row follow R1
- one road (Q12): fit_with_fixes -- R1 (a) keeps one road for the knowledge (one writer command, one printer, one cut)
- factory node (project differs / free agent): fit -- both answered, unchanged roads
- VARIETY: fit -- an unknown entry place or print refuses the measuring arm with a door; no factory stage stops
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- `register --print`, `knowledge.py`, `context --free` reused; R1 (b) would need a second reader of the key table, named there
- CODE QUALITY: none found: no code in the spec
- size: fit_with_fixes -- r1 is 54,967 B, the designer draft cap 40,000 B (r0.1: 39,231 B); R4
- class completeness: walked C3-6 `set`/`add`/`applicable` and the key table's `source_must_be` (R1); C3-2 FREE PATH order and the knowledge spec's c1; C4-1 cause list, `go_on_without` road and C4-1 edges `--stale` (R2); C4-13 register refusals and C4-15 STORED FORM (F1); FACTORY.md section 2 both paragraphs and section 5 (R3); seeded.py compare callers (addition 2)
- probe: none -- plan gate on a spec fix round, no new code behaviour
- overall: blocker -- one blocking finding (R1, with addition (1)), fixable in text in a2, the `for C0-2 and C0-3` line, section 4 and E; failure_class recon (the C3-6/C3-2 print scope of key rows was not read); every r0.1 finding else fixed

## Findings

R1 (blocks; recon) a2 writes a row naming a key by `knowledge.py set`, then takes the `knowledge` cell and B's appended bytes from `context --free`'s block. That block is `applicable()`: C3-2 FREE PATH "every live project entry with its `applies` and rank"; C3-6 `applicable` "-> live entries of that stage (`applies` holds it or `all`)"; `set` "-> a value row", with no `--applies`. A key value row is therefore not in the block. Input: `knowledge: [commands.test: "npm test", "Tests live in e2e/"]`. Output: `free+factory`'s agent can `knowledge.py get commands`; `free+pages+knowledge` gets only the prose entry; the two `knowledge` sha256s are equal, so K11 and C4-7 K6 pass while B lacks knowledge A has. That is an unmeasured bias toward the factory, and decision 10's "the same for both arms" is claimed from bytes that do not cover the row. Section 7's "`free+factory` against `factory` also proves the same knowledge was written" is false for key rows. Addition (1) makes it worse: `add` needs `--applies` and `--scope`, which a2 leaves unset.
Fix, a fork for the Lead (recommended (a)):
- (a) a2 OLD ``a row naming a key by `set <key> --value <v> --source found:project.yaml`, any other by `add --text <row> --source found:project.yaml` (the other arguments as C3-6 names them); a row whose key has `source_must_be: person` -> refused naming it, door "drop it from `knowledge:`: a right is her word, never the operator's (P13)";`` NEW ``every row, a string, by `add --text <row> --source found:project.yaml --applies all --scope project` (C3-6's `--by` as the knowledge spec names an operator writer), so every row lands in the block `context --free` prints and in its sha256; never `set` (a value row is outside that block and would reach one arm alone), so no row sets a key or a right (P13);``. The `for C0-2 and C0-3` line takes ``every row a prose entry (written by `add`), never a key row``; section 1's AR-3 line becomes ``no row is a key value row, so no `source_must_be` applies (an entry grants no right, C3-2's fence line)``; section 4's P13 row drops its `repositories` case (or keeps it as "written as an entry, grants nothing"); the defaults row drops "a key row -> `set`"; E keys 148 and 149 are replaced by the NEW's opening words; section 7's addition (1) bullet is dropped.
- (b) keep `set`; then the `knowledge` cell must also cover the value rows (a second print, e.g. `knowledge.py list`, appended to B too), and the person-only refusal must be knowledge.py's own (A10: "`set` of a `source_must_be: person` key ... with `found:` ... is refused"), read from its refusal, never by arm.py reading the key table (a second reader, AR-3). It costs a second road for the knowledge bytes.
- For either: a `for the knowledge spec (K1)` line: "C3-6 names the `--by` value of a writer with no launch (the measuring operator's `prepare`)"; C3-6 at HEAD has `--by <agent:role>` only (search below).

R2 (fix before merge, non-blocking; spec) b1 says "in live and night the path stays the fallback", and section 1 says "a live session that calls `start --route none --follows story` on a PROVED launch -> b1 gives it no chosen cause". But the card does not say what `start` does then: run, refuse, or write a `decisions` row with no reason. The C4-1 builder decides, and taking it "as written" is the unsafe reading. The gap was already at HEAD (the same cause list, no outcome for a call meeting none of them), but b1 rewrites this very clause. Live `go_on_without` after a launch error is not hit: C4-1 edges send a live launch error to `host_adapter probe --stale`, so the launch is no longer PROVED and the fallback cause holds. Fix (the decision is the Lead's): b1 NEW OLD ``in live and night the path stays the fallback of a flow the harness cannot launch, W-523PKP)`` NEW ``in live and night the path stays the fallback of a flow the harness cannot launch, W-523PKP; a `--follows` call that meets none of these causes -> refused naming it, door "start the flow by its route: `start --route <route id>`")``, plus one E `present` key with those words and one section 4 row (a live `--follows` call on a PROVED launch -> refused). This lies inside b1's owned line (S1 widened by ruling Q6).

R3 (non-blocking) Section 5 answers FACTORY.md section 2's "who leads the chosen flow" paragraph and section 5's line, but not section 2's "**Агентский путь**" paragraph. That paragraph lists the causes exhaustively: "нет профиля или запуск агента в ней не подтверждён ..., либо нет возможности". OLD ``section 2's "who leads the chosen flow" paragraph`` NEW ``section 2's "who leads the chosen flow" paragraph and its "agent-led path" paragraph (the live causes, still exhaustive for live and night)``.

R4 (non-blocking; for the Lead) r1 is 54,967 B against the 40,000 B designer draft cap (`wc -c`). The fix round rewrote the file whole instead of returning `decomposable`. Keeping it or splitting it is the Lead's decision, as was ruled for the knowledge spec.

## Seam and class notes

- b1's OLD shares no span with the knowledge spec's or the launch-text spec's pairs (spot-check 3); per K2, b1 is re-hit after both land.
- The knowledge spec's c1 puts the `areas:` line after the fence and the common line right after the entries, so F4's cut takes it.
- R1 (a) also closes addition (3)'s twin and the person-key refusal, with no new reader.

## Spot-checks

1. F1 premise: part3b C4-13 `register --print|--write`: "prints the fragment ... and the place; and the entry line (`craft-pages.yaml` `common.entry_line`, `<package>` as the stored package path, C4-15) at `entry_place`". C4-15 STORED FORM stores a path "under the project root relative to it", so the carried bytes resolve to the clone's own installed package. C0-4 HEAD already requires the source's installed executable ("none in the source -> refused").
2. F2 / R2: C4-1 edges: "host launch error ... -> `host_adapter probe --stale`"; and "in `mode: comparison|night` no `--stale` write and no switch". So live `go_on_without` runs on a launch that is not PROVED.
3. Seams: `capability the request needs|agent_path|route none` in the knowledge-area and launch-text specs: 0 and 0. Positive control: `fence|common knowledge line|common line` in the knowledge spec, same tool: 12.
4. R1 premise: C3-6 CLI `set ... --by <agent:role>` -> "a value row"; `add --text ... --applies <ids|all> --scope project|story:<id>`; `applicable` -> "live entries ... (`applies` holds it or `all`)". `--by` forms in C3-6: those 2 lines only.
5. F14: `grep -c "def test_" forge/tests/test_score.py` -> 24. Base: origin/main 6359ee97 is an ancestor of HEAD e3f9465f (`merge-base --is-ancestor`: yes); not equal.

## Trail

Read: the r0.1 review; rulings sections "C0-4 new arms spec" and "... after the r0.1 review" and the two later sections; the r1 spec whole; part3b C4-1 (start signature, causes, `go_on_without`, edges), C4-13 register line and key table, C4-15 STORED FORM; part3 C3-6 CLI and source rules, C3-2 FREE PATH; part2 C0-4 install clause, C0-5 Delivers; FACTORY.md lines 39, 49, 175; arm.py `fingerprint`/`compare` (236-249); seeded.py `matches` (886-888); the knowledge spec's c1 seam line.
Build (/tmp/claude-0/s/677096537136/scratchpad/t-10210PKP-1/tree, `git archive HEAD`, HEAD e3f9465f): `apply.py` -> a1..a10, b1, b2 each "OLD 1 NEW before 0", `applied 12`. Witness, build: `PASS` (rc 0). Witness, repo root (negative control): rc 1, 40 lines. First: `part2.md: missing 'never an arm on the agent-led path taken because the launch is not PROVED (C4-13; a row of `forge/tests/test_score.py`)'`; last: `part3b.md: still there 'equal in every field but the arm's prompt and package'`. `python3 -B forge/tools/refs.py check` on the build: `refs: green` (rc 0). Diff of the build's forge/specs against the repo: part2 14 lines, part3b 4 lines, nothing else.
