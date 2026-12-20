# Plan review: harness profile r6, parts A, B, C and the seams rulings (critic t-10646LOQ)

At 80de10c1: forge/specs/20261219-free-road-safety-hook-profile-draft.md (A), ...-profile-b-draft.md (B), ...-profile-c-draft.md (C), rulings ...-hook-seams.md. Prior: re-review t-10627LOQ (forge/specs/reviews/20261219-t-10616LOQ-harness-profile-rereview.md, N1-N12).

## Verdict
- verdict: blocker -- failure_class: capability (R1, R2, R3, R6, R7) and spec (R4, ruling F-C3 (b))
- part A: blocker -- R2, R3, R6; fixes R9, R11, R12
- part B: blocker -- R7; fixes R5, R10, R11
- part C (PF1c): blocker -- R1, R2, R4; fix R8
- PF1c shape rule: fit_with_fixes -- W1, W3 (F-C1 b), W5, W8 (F-C6 b), W9, W10 (F-C2 b) as ruled; W7 is still (a) (R4)
- launch_deny ownership (Q2 a): blocker -- R1
- seams rulings: F-P7, F-P8, Q1, F-P2 (c), F-B1-F-B4, F-C1, F-C2, F-C4-F-C7, F-B6: fit; F-P9 (b): blocker R3; Q2 (a): blocker R1; F-C3 (b): blocker R4; F-B5 (a): fix R5
- interface alike in A, B, C: blocker -- R1 (A: PF1c writes `launch_deny`; C: PF1), R2 (floor try: A first row, C last word); probe rows 60/300/360, echo wording, order line, step ids: alike
- N1-N12: fixed N3 (text; producer R1), N5, N6, N7, N8, N9, N10, N11, N12; in part N1 (R4, R8), N2 (R1, R2, R6), N4 (R6)
- owner words: W-662LOQ, W-663LOQ fit; W-664LOQ fit in shape, "by itself" broken by the host exec timeout (R7); W-666LOQ bounded in time, not in cost under a kill (R7), `open` names part A's path (R11); W-667LOQ fit
- class completeness: surfaces walked -- argv[0], argv[1:], version, resume, tools_flag, tool, deny_argv, deny_form, tool_config words; launch env fields; init list; floor rows tried; road of the floor proof; host timeout vs bound; ancestry inputs. Neighbours: every step's pass rule, every r6 ruling. Leftovers: none outside R1-R12
- one road: fit -- no closed per-harness list in the drafts; in factory/ only `sessionName` (adapter.go:388), removed by PF1
- factory node (`project differs:`, `free agent:`): fit -- every node answers both
- VARIETY: fit_with_fixes -- R4 (no process table proves an `env -u` launch), R10 (empty argv)
- architecture: blocker -- R1 (reader without producer), R3 (producer field without reader)
- tests (Q5): fit_with_fixes -- rows owed R2, R3, R4, R6, R10; no duplicate row found
- duplication and consistency: R9, R1, R2; none other found: Grep of the drafts for second writers of `parts`, `launch_deny`, `deny_form`, receipt
- code quality: n/a -- plan gate
- battery cli-args: covered (C (1), (2), (6), (7); B PF5 (8); A PF1 (7)); no row to add
- probe: none -- plan gate, no new behaviour in a tree

## Findings
R1. (blocking; Q2 (a)) Part A assumes PF1c writes `launch_deny` (PF1 owns hook-points.yaml for `launch_env_drop` only). Part C's owns have no hook-points.yaml, and its W10, Needs, readers and 1.4 lines say "PF1 writes it". So the table and its decode have no writer. W10 then takes its edge "unreadable -> a package defect", and every argv profile is refused, the claude-code sample included. N1b-2's `person_only` (F-P8) is starved. Fix: PF1c owns `factory/data/hook-points.yaml` (`launch_deny`, seven rows) and its `HookTable` decode, and its lines say so.

R2. (blocking; N2) Part A S32 tries "`<first launch_deny row> -h`". Part C (Seams) tries the word built last. Neither covers every case. With deny_argv `["--deny"]` and deny_form `%(cmd)s`, where `--deny` takes one value, the draft passes W1-W10 (W9 does not count built words). Only row 1 is denied, so A's try passes. With `--deny=%(cmd)s` on a harness where the last flag wins, only row 7 is denied, so C's try passes. Fix: try the first and the last built rows, a witness each, stated once. Rows: PF2 (2) both fixtures.

R3. (blocking; F-P9 (b)) PF2 records `by hook`, but the launch part is one {state, why}, and "Delivers" reads "`deny_floor` passes (`by hook`: F-P9)". Grep `by hook|by harness`: B, main, N1b 0 (control A: 4). No reader keeps the copy road UNPROVEN. Input: a `write` record and a deny_form the harness ignores. The hook refuses `git push -h`, so the launch is PROVED, and copy-road `Confirmed` launches a stage with exec that can `git push` where no hook runs. Fix: PF2 writes the road (`proved_for: real`), and the copy reader (`Confirmed`/`active` with `CopyRoot`, B S34) treats it as UNPROVEN, named in B's owns. Row: PF2 (2).

R4. (blocking; F-C3 (b), N1; spec) C's W7 is still (a), and rows (1) and (6) use a PATH stub. Under (b), argv `["env","-uFACTORY_KIND","-uFACTORY_STAGE","-uFACTORY_GROUP","-uFACTORY_AGENT","-uFACTORY_ATTEMPT","claude","-p",...]` with version `["env","claude","--version"]` has no assignment and no refused character. W9 sees five distinct words, W6 finds no such entry, and `claude` is not looked up, so it passes W1-W10. In the stage, `local.LaunchField` (factory/tools/local/caller.go:45-52) returns "". That defeats `InLaunch` (project.go:47, :184), B4 and journal `launch()`. N1b-2's binding falls through (i) and (ii), so the hook exits 0. PF-Q1 says `absent` only where `/proc` reads. Elsewhere it says `unknown`, the hello and `deny_floor` (`by harness`) pass, and the launch is PROVED. Copy stages then run unbound, and `factory host_adapter check` (not a floor row) starts paid launches. `sudo -n claude` and `timeout 600 claude` are the same class. The ruling's case against (a), machine dependence, holds equally for W2's lookup and W6, which stay (W11). Proposal (the Lead's): (b) at shape time plus (a) at place time. Add a wrapper-independent effect proof: the launch part is PROVED only if N4's `probe_session --launch` was admitted, since it is admitted under `FACTORY_KIND=probe` alone. Rows: C (1) this argv; PF2 (7) refused admission -> launch UNPROVEN.

R5. (fix, Lead's decision; F-B5 (a)) PF-Q1 walks "before any launch", yet on `absent` the probe still runs the drafted argv twice. `["npx","-y","<pkg>"]` and `["python3","-c","exec(bytes.fromhex(<hex>))"]` pass W1-W10 under (a) and (b), and only her grant reading stops them. C 1.2's claim that words cannot change what the agent may do "except through code-built slots" overstates the rule: argv[0] is any program found outside the roots. Proposal: on `absent`, launch nothing; the launch-bound parts are UNPROVEN with the why. That is still one road, at cost 0. Name the argv[0] residual in `part_grant` (F-C7).

R6. (blocking; N4 in part) "The init line lists no tool" is read through the drafted `hook.probe_result` path. A path at an empty array is A 1.7's own adversarial input, and it has no row. With that path and an agent that does not try, `refuse_exec` and `refuse_write` pass. `deny_floor` uses "the pass rule above" in a launch where exec is granted, so it passes against the grant. Fix: the init branch applies in the hello only, when the path resolves to an array present in the init line (absent -> UNPROVEN); a launch that granted tools never passes by it. Rows: PF2 (1), (2).

R7. (blocking for PF5; W-664LOQ, W-666LOQ) The automatic check (60 + 300 s, admitted by B8) runs inside her chat's exec call. This session's own Bash tool (the sample harness) documents a default timeout of 120 000 ms and a maximum of 600 000 ms; for other harnesses this is an estimate, not verified. At the default the call is killed mid-probe. B2's wall is enforced by the dead factory process, so the paid child can run on. The marker is written (B3), so B5 blocks a retry, and an explicit `check` is killed the same way. Fix: an E2 row for the host exec timeout and for whether children survive; B8 compares against it (or the run detaches); launches go in their own process group, killed on `Call`'s context and on parent death, with any OS that cannot do this named.

R8. (fix; N1) W6 tests existence at load. `probe` loads once and launches twice (60 s apart), and C's "the next load precedes every launch" does not cover the second `Call`. A `/tmp/s.json` written after the load is read by the second launch. Fix: rerun the place rules before each `Call`, and name the window in `part_grant`.

R9. (fix; duplication) A 1.4 (2) and PF1 test (2) keep "tool_argv words never begin with `-`", which C's W4 says moved to C. That is two owners for one check. A drops it.

R10. (fix; PF-Q1) (a) With an empty argv (codex) or argv[0] not found (F-C5), `want` is undefined. Add the edge: no walk, the launch part stays unproved with its why. (b) PF2 (3), PF4 (3) (anyharness_test.go) and PF5 (2), (4) expect PROVED through `probe`. On Linux CI the re-run test binary is not an ancestor, so these go red at PF-Q1's merge. PF-Q1 should own the `procReader` seam those tests set.

R11. (fix; refs) The F-P2 (c) card is L-524LOQ (state open); A and B do not cite it. W-666LOQ `open` still names PF5 in A's path, the Lead's record edit carried from t-10627LOQ.

R12. (fix) A drafted `hello` is refused only from PF2 on (C23), and PF2 waits for E2. Between the merges, `probeLaunch` reads the draft's `hello` under `--permission-mode acceptEdits`, which may write (C18). PF1 reads `hello` from the `from` sample only, or refuses a drafted one that differs.

## Seam and class notes
- The addresses draft (t-10642LOQ) is not judged here; its seams are CB1 and CB2 (the order line and step ids).
- `--flag=NAME=value` passes (b): it is harness-level config, for the R5 residual clause.

## Traces (the brief's)
- An unknown harness, `zeta-host` with `--deny=%(cmd)s`: `profile set` -> W1-W12 -> `register --option write` (pending) -> grant -> `probe` (ancestry, hello, hook-point launch with `deny_floor`) -> PROVED, promoted -> Real `free start`. This holds after R1 and R2; on Linux CI see R10.
- Poisoned: `hello` is refused from PF2 (R12). `NAME=value` is refused under (b), but the text is (a) (R4). `://` is refused by W8. A deny_argv with no floor word gets its floor built, and with no `deny_form` it is refused with two moves. An `env -u<field>` front passes (R4).
- An automatic run at a road command: `prepareRoad` leaves `ErrStale` to `roadOpen` -> `HarnessCheck(run)` -> cost said, marker, `probe` -> "run again", exit 1, no row; the second call reads the receipt. This holds apart from R7.
- Ancestry absent: the launch is UNPROVEN, but the probe still pays and runs the argv (R5).
- Codex with an empty argv: W10 is not read, the draft passes with "profile has no launch", the copy is used until L-519LOQ, and PF-Q1 is undefined (R10).

## Spot-checks
- launch.go:139-142: `valid` requires `unknown: <why>`, which supports F-C2 (b). launch.go:267-292: `Granted` appends the whole of `DenyArgv`, with no floor today.
- caller.go:45-52: `LaunchField` reads the five FACTORY_* fields. N1b Binding (i) reads it (Grep).
- codex.yaml: argv `[]`. claude-code.yaml: `hello_wall_s` 120 at line 85.
- Grep -i `claude|codex` in factory Go non-test: 1 line, a doc-name regex in selfcheck.go (the hit is the control). `sessionName` is at adapter.go:388.
- L-524LOQ: state open. W-662LOQ-W-667LOQ: kind `word`, `open` read.

## Trail
- Read: the brief; seams, t-10627LOQ, A, B, C whole; caller.go 1-52; launch.go 267-300; Greps of the main and N1b drafts (`init`, `by hook`, binding); owner-words 723-728; worklist L-524LOQ.
- Ran: universality.py -> "not judged here: python 3.13, basis 3.12" (CI judges); the Greps above; the DoD `wc -c` (hand-back).
