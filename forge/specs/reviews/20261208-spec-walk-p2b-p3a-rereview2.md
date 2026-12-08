# Re-review 2, t-9650: p2b (R2, R3, R4) and p3a (F1) after fix rounds t-9644, t-9645 (critic, 08.12.2026)

Object: `git diff d727e90 b3d0a90` on `forge/specs/20261208-spec-walk-p2b-draft.md` and `-p3a-draft.md`, end state judged (both files at HEAD 89147ea equal b3d0a90). Verdicts under review: `20261208-spec-walk-p2ab-rereview.md` (t-9639: R2 blocking, R3, R4) and `20261208-spec-walk-p3-rereview.md` (t-9642: F1 blocking). Rulings: U20, U25, U26 (`forge/specs/20261208-spec-walk-p2-4-seams.md`). Base of Old quotes: cd2b6e0 (`/home/user/wt/merge-20261208`, measured: HEAD cd2b6e0, clean).

## Verdict lines

- p2b draft: fit_with_fixes -- 0 blocking; R2, R3, R4 fixed; N1, N2, N3 fix before apply, non-blocking.
- p3a draft: fit_with_fixes -- 0 blocking; F1 fixed; N4 fix before apply, non-blocking.
- U20: applied as written. The text of P21, P26 and P34 equals the ruling.
- U25: applied as written in P1, K3, P16, P18, the test row, the clause name and the G2.1/`reds` sentence. P17 is not named by U25 and was left unscoped (N1).
- U26: applied as written. R3 is in P1's signature. R4 (a) is in P1, K3, P18, section 1 and section 7. The third-question line "`evidence.py` ... unrelaxed" is now true.
- p3a replay text against p2b's scoped list: fit_with_fixes. The probe is off the list in both drafts, and P26 and P34 cite C4-4's two roads. P21's parenthesis "the critic's one re-run" is unconditional, but a replay re-run at `reds` stands as tool-run in p2b (N4).
- old quotes: fit. There is no new Old: the `Old:` lines are byte-identical between d727e90 and b3d0a90 (p2b 18, p3a 40 lines extracted; the extractor's control is those counts). These quotes were counted once at cd2b6e0 in t-9639 and t-9642.
- line references: fit -- 0 hits in each draft. Control: the same regex finds 3 in CLAUDE.md.
- sizes: fit -- p2b 39777, p3a 39633 bytes. Headroom is 223 and 367 bytes, so the N1-N4 fixes are sized to fit.
- refs.py check (DoD): green.
- one road: fit_with_fixes. N1: two readings of G4.5's relaunch set.
- VARIETY: fit. An unknown re-run status gives `unknown`, judged by the critic. Missing evidence is kept and marked (W-383). A stage or group outside the gate is off the list, with no silent default.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- N1, N3, N4. Grepped: `probe_per|rerun_per` over every draft (p2b 8, others 0); `project's own (test )?tool|own runner` together with `record` over the drafts (analogs below).
- CODE QUALITY: none found: spec text only.
- tests: fit. U25's row "a probe run not on it" is in P6. No row is owed for G2.1 or `reds`: no re-run is owed there, so there is no behaviour to test.
- factory node: fit. P6's `project differs:`, `free agent:` and third question are kept. The third question is consistent after R4 (a).
- class completeness: I walked every site of the re-run list in p2b (P1, K3, P6, P16, P17, P18, sections 1, 6, 7, 8, F2) and every "own tool -> record" sentence in the drafts (U20's class). Every site of the G2.1/`reds` sentence was read against the frame's critic gates (G3.C, G4.C, G6.C only).
- probe: none -- a plan re-review; no code, no runner with `--root`.

## Per-finding table

| finding | state | where |
|---|---|---|
| R2 (blocking) | fixed | P1 "On the list only runs under a performer launch of the gate's own stage and group; ... (probes, re-runs) are off"; K3; P16; P18 `rerun_per_agent_run`; P6 test cell; G2.1/`reds` tool-run sentence (P1, section 6); sections 7, 8. Residues: N1 (P17), N2, N3 |
| R2 neighbour: probe run | fixed | `by` a `critic.py` launch is off (P1, K3, P18) |
| R2 neighbour: G2.1 | fixed | stage scope, plus tool-run with its command (P1) |
| R2 neighbour: `reds` | fixed for road (a) | tool-run (P1). Road (b) has the same gap (N2) |
| R2 neighbour: group split | fixed | "of the gate's stage and group" (P1, P16, P18) |
| R2 optional: own name | fixed | `rerun_per_agent_run` beside `probe_per_autotest` (P18, section 7) |
| R3 | fixed | P1 `[--evidence <path|url>]...` |
| R4 | fixed, option (a) | P1 rows `obtained_by: agent`, `of_run`, "proof of that run only, never G4.2 tool evidence"; K3; P18; section 1 AR-7; section 7 |
| F1 (blocking, p3a) | fixed | P21 = U20 verbatim (both roads, the W-383 clause); P26, P34 "`run_tests.py run|record --replay` as C4-4's two roads say" |

## Findings

N1. Fix before apply, non-blocking (p2b P17; a residue of R2's class: my t-9639 fix list left P17 out).
- **The text.** P17 relaunches `critic.py` for "the agent-command runs with no counted re-run". P16 and P18 are now scoped. P17 is not: a critic probe made with `--command` is an agent-command run with no re-run.
- **Failure.** In a project with no `commands.test`, G4.5 is unmet because test T2 has no probe. A builder computes the relaunch set from P17's words. That set includes the critic's own probe runs, so the relaunched critic is asked to re-run its probes.
- **Also affected.** F2 recommends "P17's words" for C4-1 and C4-2.
- **Fix (about 40 bytes).** "the agent-command runs on G4.5's list with no counted re-run".

N2. Fix before apply, non-blocking (p2b P1's last sentence "a `record` takes road (b) (A9, A28 cite)"; new wording in r2).
- **The gap.** Road (b) has the critic open the evidence "at G4.C". The frame has critic gates only at G3.C, G4.C and G6.C. At G2.1 (stage `product`) and at `reds`, no critic opens the evidence of a `record` run.
- **Failure.** P18 counts a live `evidence` row with `of_run` as proof, and code never opens evidence (P27). A remote-stand health check recorded at G2.1 with a screenshot of another stand is then "proven" and no one judges it there. This breaks section 1's AR-7 line, "proven only by its evidence" the critic opens.
- **Fix.** Name the opener per site. At `reds` it is the person at G5.P, who sees the evidence with the bug (U21 (b) already sends it there). At G2.1 it is the critic at G6.C ("conclusions match evidence"; that G6.C reaches G2.1 evidence is an estimate, not verified). Otherwise say it stands, shown with its evidence. The choice is the Lead's.
- **Siblings.** p2e A9 and p3c A28 cite this sentence (U31).

N3. Fix before apply, non-blocking (p2b section 1 AR-27/AR-28 line and section 6, first bullet; a restatement against P1).
- **Section 1.** It still reads "a run without its re-run ... never read as passed". P1 and U25 say that at G2.1 and `reds` such a run "stands as tool-run".
- **Section 6.** It reads "else "not proven" (AR-27), at G2.1 and `reds` shown with its command". A reader can take this as "not proven at G2.1", the opposite of P1.
- **Fix (about 30 bytes).** Section 1: "a run owing a re-run without it". Section 6: "...; at G2.1 and `reds` it stands as tool-run, shown with its command".

N4. Fix before apply, non-blocking (p3a P21 parenthesis; U20's verbatim text, written before U25).
- **The text.** P21 says a `run --replay` with the agent's command gets "the critic's one re-run".
- **Against base A25.** RED REPLAY says the `reds` performer "records a new replay ... and reruns (G5.2)". REPLAY RUN says it runs "once, right after recording, in the same launch". That replay run sits under a `reds` performer launch, where p2b makes it tool-run with no re-run owed.
- **Failure.** A builder of A25's texts reads P21 and expects or adds a critic re-run of a `reds` replay. That is a second reader of the list, against C4-4.
- **The `record --replay` branch.** It says "proven only by evidence the critic opens", which has N2's gap at `reds`.
- **Fix (about 40 bytes).** "(`command_from: agent`: C4-4 road (a); tool-run at `reds`)". The `record` branch cites C4-4 once N2 is settled.
- **Who decides.** This departs from U20's verbatim text, so it is the Lead's call.

## Seam and class notes

- **U20's class outside the fix diff.** The diff left these untouched, so they are not findings of this round. Each is named with its file for the Lead to route:
  - `forge/specs/20261208-spec-walk-p2b-draft.md` F4 (the C2-4 page sentence): "a run by the project's own tool goes to a file first ..., then `run_tests.py record`". That is the route U20 corrected. Smallest text: "a run code can launch: `run_tests.py run --command`; where it cannot, its output to a file first, then `record`".
  - `forge/specs/20261208-spec-walk-p2f-draft.md` (C4-4 thin node): "a run by the project's own tool recorded with `obtained_by`". This is ambiguous between the two roads.
- **R4 (a) residue, the Lead's ruling, not a finding.** G4.2 reads "applicable run or tool evidence". A `record` run proven by its own agent-supplied file still counts as a run. The guard is C4-4's scope ("tests code cannot reach") and the critic's G4.C read, as U26 chose.
- **`record` proof.** `runs.evidence` and `evidence.of_run` carry one link both ways. That is what U26 asks for, and P18 reads both, so it is not a second form.

## Spot-checks

1. **The probe premise.** Base part 3 C3-3 counts "a probe only when its `by` matches a `critic.py` launch event" (N6 pattern). Frame Row `by` is "(agent + role)". So "under a performer launch" can be measured by code.
2. **The `reds` premise.** It is a stage ("`product`, `tests`, `reds`", part 8). Its gates are G5.1-G5.P, and there is no `reds` critic gate (frame section 3 `G[0-9].C` rows: G3.C, G4.C, G6.C).
3. **The predicate list.** Base C3-3 holds "predicates (closed list)", and P18 adds the new name inside it.
4. **Nobody else names the predicates.** `probe_per|rerun_per` gives 0 in all other drafts and 8 in p2b. A34 changes at apply (U31).
5. **The rulings.** I read U20, U21, U25, U26 and U31 whole, and W-383's record head (kind `word`, scope factory).

## Trail

- Read: both prior verdicts whole; the seams rows U20-U31; p2b whole at b3d0a90; p3a P19-P26, P34 and its fix log; the word diffs of both files.
- Read at cd2b6e0:
  - frame section 3 rows G2.1, G4.2, G4.3, G5.x and the `G[0-9].C` rows; the frame Row line;
  - part 3 C3-3 (the predicate list, the N6 sentence);
  - part 5 A25 REPLAY RUN and RED REPLAY;
  - part 8 `reds` lines.
- `git diff --quiet b3d0a90 -- <2 drafts>` -> same; `git log --oneline d727e90..b3d0a90` -> 5 commits (p3a's in e10ddad).
- The `Old:` lines of both revisions were extracted to `/tmp/claude-0/s/162320899550/scratchpad/t-9650-1/` and diffed -> identical (18, 40). `grep -c -i old` gives p2b 32/32 and p3a 73/73.
- Line-reference regex over both drafts -> 0 (CLAUDE.md control 3).
- `grep -c -i -E 'probe_per|rerun_per'` over the drafts -> p2b 8, others 0.
- `wc -c ... && python -B forge/tools/refs.py check` -> 39777 / 39633; "refs: green" (3 COORDINATOR "not judged" lines, legacy).
