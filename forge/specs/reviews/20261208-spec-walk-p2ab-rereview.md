# Re-review t-9639: p2a (split into p2a1, p2a2) and p2b drafts after fix rounds t-9626, t-9627 (critic, 08.12.2026)

Object: `git diff 0a0e410 d727e90` on `forge/specs/20261208-spec-walk-p2a-draft.md` (now a pointer), `-p2a1-draft.md`, `-p2a2-draft.md`, `-p2b-draft.md`. Verdict under review: `forge/specs/reviews/20261208-spec-walk-p2ab-review.md` (t-9621). Rulings: `forge/specs/20261208-spec-walk-p2-4-seams.md` U1-U19, U1 as corrected by W-383. Base of Old quotes: cd2b6e0 (`/home/user/wt/merge-20261208`).

## Verdict lines

- p2a1 draft: fit_with_fixes -- 0 blocking; R1 fix before apply (P2A-5's class list, read with p2a2).
- p2a2 draft: fit_with_fixes -- 0 blocking; R1 (P2A-5 lives here).
- p2b draft: blocker -- 1 blocking (R2); R3, R4 fix before apply, non-blocking. failure_class: capability.
- p2a pointer file: fit -- 234 bytes, names both parts and their forks.
- findings of t-9621: N1-N10, N14 fixed; N6 not taken by ruling U1 (applied as written); N11, N13 other drafts; N12 closed by U12 with no text (p2b and p3a agree). Table below.
- U rulings naming these drafts: U1 (p2b C4-4, G4.5, C3-3 predicate; p2a C4-2 sentence), U5 (cited in C4-1.10), U9, U11, U12, U15: applied as written; U1 has a scope gap in its p2b text (R2).
- old quotes: fit -- every Old of the three drafts occurs once at cd2b6e0: p2a1 26/26, p2a2 22/22, p2b 26 quote parts (P1-P18, heads and tails apart); no two Olds overlap on one base line.
- line references: fit -- none in the three drafts (positive control: the same pattern finds 4 in p2e at 0a0e410).
- sizes: fit -- p2a1 28444, p2a2 26168, p2b 39495 bytes (p2b has 505 bytes of room: R2's fix must cut elsewhere).
- refs.py check (DoD): green.
- headings: fit -- none starts with a card id.
- one road: fit_with_fixes -- R4 (one agent-supplied file, two labels).
- VARIETY: fit -- no evidence -> kept and marked (W-383), unknown runner output -> the critic, unknown delivery -> `unknown`, `state` absent defaulted by S3 form.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- R1 (list wording left beside the map), R4. Grepped: `stops_waived` over base spec files and sibling drafts; `refusal_relaunch_max` over base spec files; `two roads|C4-4|re-run` in p2e, p3c; `probe` in p2b.
- CODE QUALITY: none found: spec text only. R2 notes the predicate name `probe_per_autotest` now also checks re-runs.
- tests: fit_with_fixes -- N3 got K11 and a test-row cell; K2/C4-1.6 now agree. No row for a probe run's place on the re-run list (R2).
- class completeness: walked every `stops_waived` text at base (C3-2 Stops line and K6, C3-6 note, K8, key row, frame P13 line, axis 9, 2a `at_stop`, 2c ORDER) and in p2d, p2e; every `refusal_relaunch_max` text at base (A1, A26, A28, A36, part 6 X4, frame); every runs row source that reaches P18's list (performer runs, probe runs, re-runs, G2.1 health checks, `reds` confirming runs).
- probe: none -- plan re-review; no code, no runner with `--root`.

## Per-finding table (t-9621)

| N | state | where |
|---|---|---|
| N1 | fixed | map `stops_waived.<stop id>`, own answer each: p2a2 C4-3.2, C4-3 K5, P2A-5; p2a1 C4-1.10, K9. Residue R1 |
| N2 | fixed | p2a1 C4-1.2 (last tool line), C4-1.11, K6; p2b P2, P10 (`bind --all`) |
| N3 | fixed | p2b P2 (exit 3 only busy/unreadable; content -> gap row, exit 5), P4 K11, P10, P11, P12 K12, P13 |
| N4 | fixed | p2b P9 (`item` a record row, `doc` kept; absent `state` -> `written`/`confirmed`) |
| N5 | fixed by U1 | p2b F1 settled, scope and cost per road |
| N6 | not taken, by ruling | U1 keeps one status equality per test; p2b P1, K8 |
| N7 | fixed (this topic's side) | p2b P1 "C4-4 two roads"; p2a2 C4-2.7 the critic's act only |
| N8 | fixed | p2a2 C4-3.3, C4-3.11, K8 (files under `collect/words/`, FK5 (a) exists in the collector card) |
| N9 | fixed | p2a2 C4-3.5, C4-3.12, K7; p2a1 C4-1.6, C4-1.12, K8 |
| N10 | fixed | p2a1 C4-1.10, K9: confirms nothing, `approved_plan_seq` stays `null`; agrees with p2d F-p1 (U5) |
| N11, N13 | other drafts | p2d, p3c |
| N12 | closed by U12 | p2b section 7 and p3a Q1 both: the phase-5 amended-by pass strikes `A25` |
| N14 | fixed | p2a1 C4-1.6, F-2a.1 (Old widened); analogs A1, A26, A28 -> P2A-6 (decided, the Lead applies); base grep confirms those three are the only "refused ... times" texts |

## Findings

R1. Fix before apply, non-blocking (p2a2 P2A-5; class completeness of N1's fix). P2A-5 turns `stops_waived` into a map whose values are `waived|asked` and names only the C3-6 note, C3-6 K8 and p2e's adversarial line. Base texts that still read it as a list, where a stop that is "listed" is waived:
- frame P13 line ("waives listed stops");
- frame axis 9 ("waives listed stops");
- frame 2a `at_stop` ("A stop listed in key `stops_waived` ... is not waited on");
- C3-2 Stops line ("may list", "a listed stop is skipped");
- C3-2 K6 ("a `stops_waived` list holding G6.P").
- Failure: the person waives G3.P (Q-5) and later revokes it, so the row becomes `stops_waived.G3.P: asked`. G3.P is still a key in the map, so the frame 2a sentence reads it as listed and skips the stop. Only C4-1.10 ("row is `waived`") reads it right.
- P2A-5 also gives no New text for C3-6 K8 ("take that form").
- An analog outside these drafts: `forge/specs/20261208-spec-walk-p2e-draft.md` A10, "the waive option of the stop named in `--value`". Under the map the stop is the field, and the value is `waived`.
- Smallest fix: P2A-5 lists each of these texts with its New, "listed" -> "with a `waived` row". Owner: p2a's writer (the text). The Lead applies it.

R2. Blocking (p2b P1 second line, P4 K3, P16, P18; failure_class: capability). The re-run list is not scoped.
- P18 reads: "each live run with `command_from: agent` and no `rerun_of` needs a run whose `rerun_of` names it". P1 takes only `--rerun-of` and `--key test` runs off the list.
- A probe runs through `run_tests.py` (base C4-2 Probe; p2a2 C4-2.3 "run the project's test command through `run_tests.py`"). In a project without `commands.test`, which F1 names as every run of a first story, the critic passes `--command`, so each probe run gets `command_from: agent`.
- Failure: the critic probes T1 by breaking the product, and the probe run fails as planned. G4.5 then finds a `command_from: agent` run with no re-run, so `critic.py` is relaunched (P17). The critic re-runs T1 on the intact tree, and the re-run passes, so the result is "differs". By P1 that writes a `critic_findings` row and starts a fix round. If the rounds are spent, the report says "not proven: not re-run by the critic" for a probe.
- Same surface, its neighbours:
  - G2.1 health-check runs (`run --command`; p2e reads road (a) as counted at G2.1 with no re-run) fall under P18's unscoped "each live run" at G4.5.
  - A `reds` confirming run comes after the last G4, so road (a), "at G4 the critic ... re-runs", cannot happen. P1 still says it "takes the same two roads".
  - In a group-split tests stage, another group's runs fall into this group's G4.5.
- Smallest fix: P1, K3, P16 and P18 put on the list only runs written under a performer launch of the gate's stage and group (a run whose `by` is a `critic.py` launch is off: probes and re-runs). P1 says per site what road (a) means at G2.1 and at `reds`: which gate or person re-runs, or that it stands as tool-run. Add a test-row cell: a probe run is not on the list. Optional: name the new clause apart from `probe_per_autotest` (that name now also checks re-runs).

R3. Fix before apply, non-blocking (p2b P1 `record` signature; a defect the diff brought in). `run_tests.py record ... --evidence <path|url>... [--obligations <ids>]` shows `--evidence` as required, while K10, P5 and W-383 say that a `record` with no evidence is kept, marked and never dropped.
- Failure: a builder takes the signature as written and makes the option required. A CI result recorded with no link is then refused at argument parsing, and the result is lost.
- Smallest fix: `[--evidence <path|url>]...`.

R4. Fix before apply, non-blocking (p2b P1, K3, section 1 AR-7 line; DUPLICATION AND CONSISTENCY). The `record --evidence` file is supplied by the agent, yet its row is labelled `obtained_by: evidence.py`. The row also "carries the run's obligations", so G4.2 ("applicable run or tool evidence") counts it as tool evidence in its own right. The same file sent through `evidence.py attach` is labelled `obtained_by: agent` and not counted (fix 13, kept in section 1).
- Failure: a manual check run by the agent, with no capture command (K4). The agent then runs `record --output notes.txt --command manual --obtained-by manual --evidence shot.png --obligations OB-3`, and OB-3's G4.2 debt closes with tool evidence that the card's `attach` rule refuses to count.
- Only the critic's G4.C read stands behind it, and the third-question line still calls `evidence.py` "unrelaxed".
- Smallest fix, either:
  - (a) label the rows honestly (`obtained_by: agent`, `of_run: <run-id>`), counted only as proof of their record run;
  - (b) leave the text and name the relaxation of `attach` next to W-379.
- The choice is the Lead's.

## Seam and class notes

- T2 (waiver), T5/U1, T6: this topic's side is written once. C4-1.11 cites C4-4's `bind --all`, and C4-2.7 cites "C4-4 two roads". R2's scope must land in C4-4 only. p2e A9 and p3c A28 then cite it.
- U5: with `approved_plan_seq` `null` after a waived G3.P, nothing is "added after approval", so A3's late-REQ question stays silent. That agrees with U5: everything waits for G6.P. No finding.
- p2b is 505 bytes under the cap, so R2-R4 need cuts in p2b sections 3, 7 or 9.

## Spot-checks

1. The Olds: a script counted each quote over every `*light-factory-spec*.md` at cd2b6e0 (`git show`) and found one hit in the intended file for each. A same-line overlap check found none.
2. P2A-6 premise: `git grep refusal_relaunch_max` at base gives 10 hits. The "refused ... times" form appears only at A1 (part 4), A26 K12 (part 6), A28 (part 8) and frame 2a. A36 and part 6 X4 count relaunches.
3. The collector card has FK5 (a) and the `-problems.txt`/`-suggestions.txt` files (N8 premise).
4. p3a Q1 now reads "closed by U12 ... the phase-5 amended-by pass strikes `A25`", which matches p2b section 7.
5. p2d F-p1 ("runs no approval move") matches C4-1.10.

## Trail

- Read: the verdict t-9621; the seams file; W-383, W-379, W-353 (words); the brief; p2a pointer, p2a1, p2a2, p2b whole; base part 3 lines on `stops_waived` and `approved_plan_seq`, the C4-2 Delivers/Probe/deps/keys lines, frame G4.2/G4.3 rows; p2d F-p1; p2e section 1 AR-7 line, the A9 health-check passage, the A10 `stops_waived` passage and its adversarial line; p3c P11; p3a Q1; collector card FK5 line.
- Commands: `git diff --stat 0a0e410 d727e90 -- <4 drafts>`; `scratchpad/t-9639-1/olds.py` and `lines.py` (counts above); `git grep` of `stops_waived`, `approved_plan_seq`, `refusal_relaunch_max`, `exit (3|4|5)` at base; line-reference grep with control on p2e at 0a0e410 (4); `wc -c` and `python -B forge/tools/refs.py check` -> "refs: green".
