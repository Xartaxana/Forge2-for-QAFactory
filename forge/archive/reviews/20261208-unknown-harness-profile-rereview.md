# Critic re-review: HP-1 unknown-harness profile, fix round r1 (t-9801JGZ, plan gate)

Reviewed: `git diff cbd51c9 c6fa08fdf042 -- forge/specs/20261208-unknown-harness-profile-draft.md` (a full rewrite; byte-equal to the given `hp1-r1.diff`, `cmp` -> same). The question: does r1 close F1-F11 of review t-9792JGZ and owner word W-408JGZ, with no new defects. base cbd51c9 is origin/main: no (211 ahead; head 227).

## Verdict lines per finding

- F1 (probe currency): not fixed -- the profile, version and registration bindings are in place, and the re-probe after `write` is in place. Two residuals of the same class remain. A harness that loads its hooks only at session start keeps its hook points UNPROVEN for good (N1). A launch error at `next` hands off to a move no card defines (N2).
- F2 (comparison clones): fixed -- HP-P16 `prepare` carries `hosts/`, `host-probe.json` and the registration bytes, or refuses; K10 covers it; choice 9 gives the why. Its doors are N5.
- F3 (`--skip`): fixed -- `--skip` is gone. `closed_points` is written by the agent through `knowledge.py set` (W-405JGZ) and read first by `probe` (step 3, K8). RULES Delivery line 7 now holds.
- F4 (W-408JGZ): fixed in the card -- one question per place (step 4), product-repository wording, `register --write` only on a person-sourced `write`, HP-P14 (A11, that file kind only), HP-P15 (C4-5), K2, K9. Its carrier has no writer (N3).
- F5 (launch child): fixed -- cwd `<work_root>/probe/`, A12 `read`/`write_work`/`exec`; the residuals are named (error direction).
- F6 (doors): fixed -- `register` with no active profile is refused with a door. K6 names `record.py add` (C3-1); the command exists in part 3.
- F7 (C4-1 neighbours): fixed -- HP-P17 (project differs) and HP-P18 (Delivers trigger), the group lines at the head of section 3, the route-`none` edge, and the PN2r seam.
- F8 (A19 twice): fixed on HP-1's side -- HP-P11 keeps the commands and DN1 says OB-P10 cites only. OB-1 r3's OB-P10 still writes a step sentence of its own (N4, OB-1's file).
- F9 (readers): fixed -- section 8 has a line per file, the spec parts are path-keyed, the blind spots are walked, and the premise reproduces (spot-check 4).
- F10 (card id): fixed -- `### C4-13` is used throughout. OB-1 carries `### C4-12` (`onboarding-card-draft.md`).
- F11 (tests, DoD): fixed -- the new rows go into C4-5's and C4-1's tables, and the DoD names the hooks package (D-40).
- W-408JGZ (asks once, writes, A11 exception, a no is not asked again, product repository named): fit_with_fixes -- every clause is drafted. The "yes -> written" trace cannot pass until N3 is closed.
- W-403JGZ (red probe or no profile -> the common agent-led path): fit_with_fixes -- at `start` it holds (HP-P9, K3, K5). At `next` it does not (N2).
- W-405JGZ (no road per answer): fit -- `closed_points` and `hook_registration` are generic carriers. The one question is her own word.
- every refusal names a usable door: fit_with_fixes -- `prepare` on a launchless harness, and `probe`/`profile set` in comparison or night (N5).
- Olds once in target: fit -- 18 of 18 have count 1.
- no overlap with other 20261208 drafts: fit -- the only overlaps are with applied drafts' News (spot-check 2).
- size: fit -- 39,634 bytes measured. Headroom is 366 bytes, so the fixes for N1-N3 need a trim (the Revision r1 block is the cheapest cut).
- one road: fit -- `run_stage.py` takes the same route `none` with the same `agent_path` row that C4-1 takes. There is one loader, shape and probe for both origins.
- factory node (project differs, free agent): fit -- both are answered, and each passage group is answered.
- VARIETY: fit_with_fixes -- an unknown value goes to UNPROVEN plus floors, and an unproven or stale launch goes to the agent-led path. A launch error at `next` has no move (N2). "Hooks load at session start" is a harness variety with no edge (N1).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- `probe_state` becomes the one reader (HP-P10 moves C4-9 onto it). The launch-line match reuses `outward_write`'s matcher. A19 still has two step sentences (N4). `probe --stale` "every mode" contradicts the draft's own P8/N9 line and K8 (N2).
- CODE QUALITY: none found: plan gate, no code.
- tests (Q5): fit -- a row per code door, strongest first. Step 4's "not asked again" is a session step judged by the acceptance run, so it needs no code row. No duplicate row: the `profile set` battery differs in input from C4-5's event battery.
- class completeness: walked the probe-currency axes (profile, version, registration, session load time), launch-error points (`start`, `next`, comparison, night), the doors of `register`, `prepare`, `probe` and `profile set`, the knowledge-key source chain (C4-3 -> C3-6 A10), and the A19 neighbours (OB-P10). N1-N5 name what is left.
- probe: none -- plan gate, no new behaviour in a tree.

Overall: blocker, 3 blocking findings (N1, N2, N3); N4 and N5 not blocking. failure_class: capability.

## New findings

**N1 (blocking) -- F1 (i) returns on a harness that loads hooks at session start.** Carrier: card step 4 ("`write` -> `register --write`, then step 3 for the hook points"), step 1 ("Current -> 4"), and `probe_state`, which binds the registration sha256. Trace, step by step: (1) `write` -> the fragment is written. (2) Step 3 (b) prints the marker action for this same session. Its harness read the registration at startup, so no hook fires and the result is UNPROVEN, bound to the NEW registration sha256. (3) The next session's hooks are live. Step 1 finds profile, version and registration unchanged, so the probe reads `current` -> step 4. The key `hook_registration.<place>` = `write` is present, so nothing is asked. The hook points stay UNPROVEN for good: floors on every story, and the report says they are unproven while they fire. Claude Code's hook documentation says it snapshots hooks at startup (from the harness documentation, `estimate, not verified` here). That would make trace 1, the reference harness, fail its own "write -> hook points PROVED". For an unknown harness this is a variety the draft has to carry anyway. Fix (one clause): hook points UNPROVEN with the key at `write` are re-probed by their marker actions at every profile step (cheap, no launch). Or the post-write probe records `why: registered, takes effect at the next session` and binds nothing. Add an edge, and a K2/K5 row: written, the same session UNPROVEN, the next profile step PROVED.

**N2 (blocking) -- a launch error after `start` hands off to an undefined move; `probe --stale` breaks the mode rule.** Carrier: card `run_stage.py` clause and HP-P9 ("-> `probe --stale`, then `no_move`'s missing-profile move (the agent-led path)"). Grep `missing-profile|missing profile` over part 3b and the 20261208 drafts finds 2 hits, both in this draft. Control: `no_move` over part 3b has hits at C4-1. C4-1's agent-led path is only `start --route none` (`record.py init` with route `none`). Scenario: a story is on route `story`. At stage 3 `next`, the harness update breaks the launch line, which exits 1. The record still holds route `story`, and no card gives a move. RULES Refusals and doors line 7 sends a state with no move to the conductor, which "is a launch too". That is F1 (ii)'s dead end in a new place. Also, `probe --stale` runs "every mode". In `mode: comparison` it writes `host-probe.json` inside the run. The draft's own P8/N9 line counts that as broken ("a probe inside such a run"), and so does "Checks added" (`probe` refused in comparison|night). It then sends the arm onto the agent-led path, against HP-P16/K10 ("never an arm on the agent-led path"). Fix, as a fork for the Lead: (a) the story stops `stopped` with door "run the profile step of START.md, then `resume --story <id>`" (C4-1 `resume` exists); or (b) one C4-1 clause switches the record to the agent-led path from the current stage (a `decisions` row `agent_path`, reason `launch failed`, PN-2's brief). In both cases: in comparison|night, no `--stale` write and `no_move` with the error text, so the arm stays unscored and named. Add a K5 row for `next`.

**N3 (blocking) -- the W-408JGZ question's carrier has no writer.** Carrier: DN7, "writer: the Lead's choice (C4-13 widened, or C4-3's builder)". Part 3b C4-3 says: "`--scope project`: form `collect` only, no record row". Part 3 C3-6 says: "Only `answer:<qid>` of an answer row `ask.py` wrote with speaker `person` counts". As the specs stand, `ask.py ask --scope project --form critical` is refused. If it were allowed, `knowledge.py set hook_registration.<place> --source answer:<qid>` would still find no answer row and be refused (A10). Then `register --write` refuses with the door "the profile step's question", which leads back into the same refusal. The test trace's "yes -> written" fails. DN7 also names only C4-3, while the C3-6 resolver is its sibling. A line left for the Lead to place is itself a finding. Fix: an HP-P19 passage that amends C4-3 (a project-scope `critical` answer row with speaker `person`, resolvable by C3-6's source check), with C3-6 named in it. Or a proposed node with an id and an executor. The pick is the Lead's.

**N4 (not blocking; OB-1's file, `forge/specs/20261208-onboarding-card-draft.md`) -- OB-P10 r3 contradicts DN1.** OB-P10's New writes "after the version line comes the host profile step -- a profile shipped for this harness, else the profile the session assembles ..., accepted point by point by `host_adapter.py probe` (C4-13 ...)". DN1 says "cites C4-13 only, no step of its own". The Olds are adjacent in A19 (HP-P11's New ends right before "Phase 5 onboarding reuses this page"), so both apply, and A19 then describes the step twice. Fix in OB-1 (Lead): "after the version line, the profile step (C4-13)".

**N5 (not blocking) -- doors around HP-P16 and the mode refusals.** (i) HP-P16's refusal door, "run the profile step in the source project", cannot help an editor-chat-only harness (K3): its probe stays UNPROVEN. Add "or arm on a harness whose launch the probe proves (a command-line mode by her word)". (ii) After `write` into a product-repository place (trace 1), the source's `git status --porcelain` is non-empty. C0-4 already refuses a dirty source (P8), so `prepare` refuses before HP-P16's byte copy runs. Name the file and her commit as that refusal's door in HP-P16. (iii) The draft writes the refusal doors of `probe` and `profile set` under `mode: comparison|night` for `register` only (K8: "with their door"). Write them out.

## Seam and class notes

- C4-1 `next` and `resume` (N2), C4-3 and C3-6 (N3): passages here, or nodes with ids.
- OB-1 OB-P10 (N4): the Lead's file.
- C0-4 P8 dirty-source refusal against W-408JGZ's write (N5 ii).

## Spot-checks

1. Olds: 18 of 18 count 1 in frame, part 3b, part 4-2 and part 2.
2. Overlap: HP-P8, P9, P10, P12, P13, P17 and P18 match text in go-followups, rewalk-fixes, spec-walk-p2a1 and p2c. Read in place, every hit is in an applied draft's New (G12, RF2b, the p2c amends line). A span check against the Olds of every 20261208 draft finds none, apart from RF3b (applied) and stops-free-words' syntax example `Old: «x»`.
3. W-408JGZ's `open` text matches each clause drafted (step 4, HP-P14, HP-P15, K9).
4. Readers premise re-run: 0 hits in `factory .claude measure/tools .github CLAUDE.md AGENTS.md`. Control with `|journal\.py` over the first four roots: 4 hits.
5. DN7's premise reproduces (C4-3 line quoted in N3). `--about knowledge:<key>` exists (C3-6, C4-3).
6. CRLF: 0 lines in the draft. Cyrillic: only `К` (a ruling id, allowed in forge documents).

## Trail

- Read: review t-9792JGZ; the r1 draft (whole, at c6fa08fdf042); owner words W-403, W-405 and W-408JGZ; part 3b C4-1 (start, `no_move`, K6), C4-3 (`ask.py ask` signature, `--scope project`), C4-5 (claude-code.yaml facts, edges); part 3 C3-6 (source check, `raise_permission`); part 2 C0-4 (whole); part 4-2 A12 scopes and A19 Delivers; OB-1 r3 OB-P10 and the C4-12 heading; factory/RULES.md (Refusals and doors, Identity and evidence, Delivery and reporting); plan.json (C0-4, L-170JGZ, L-174JGZ).
- `git diff cbd51c9 c6fa08fdf042 -- <draft> | cmp - hp1-r1.diff` -> `same-diff`.
- `scratchpad/t-9801JGZ-1/olds.py` -> HP-P1..P18 each `1`, `n 18`. `ov.py` (span overlap) -> RF3b and stops-free-words `x` only.
- `grep -c -i "missing-profile|missing profile"` over part 3b and the 20261208 drafts -> only `unknown-harness-profile-draft.md:2`.
- `git rev-list --count origin/main..cbd51c9` -> 211; `..c6fa08fdf042` -> 227.
- size: `os.path.getsize` -> 39634.
- DoD `python -B forge/tools/refs.py check`: in the hand-back.
