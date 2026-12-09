# Critic re-review 2: HP-1 unknown-harness profile, the Lead's fix r2 (t-9807JGZ, plan gate, tier check)

Reviewed: `git diff c6fa08fdf042 ec2a9b7f774c -- forge/specs/20261208-unknown-harness-profile-draft.md`, byte-equal to the given `hp1-r2.diff` (`cmp` -> `same`). The question: does r2 close N1-N3, N5 and F1 of review t-9801JGZ without new defects. base c6fa08fdf042 is origin/main: no (head ec2a9b7 is 233 ahead).

## Verdict lines per finding

- N1 (hooks loaded at session start): not fixed -- blocker -- card step 1 now re-runs the marker actions, but the text the session follows (HP-P11), small choice 4, K1 and the `probe` CLI all still say a current probe runs nothing (R1).
- N2 (launch error after `start`): not fixed -- blocker -- the comparison|night part is fixed (no `--stale` write, `no_move`, `--stale` refused, K5, K8), and `next` -> `stopped` with the resume door is written. But the door cannot open, and the `start` branch has no move a card defines (R2).
- N3 (carrier of the registration answer): not fixed -- blocker -- HP-P19 gives the answer a writer. Its reader, A10 as OB-P9b amends it, looks in a story record that does not exist. HP-P20 amends only a deps line (R3).
- N5 (doors): fixed -- (i) and (ii) are in HP-P16. (iii) is in K8, but with a door text that differs from `register`'s own (R5, not blocking).
- F1 (probe currency): not fixed -- R1 and R2 are its residuals.
- N4: out of scope (OB-1's file). For information: OB-P10 now reads "after the version line, the profile step (C4-13; ...)".
- W-408JGZ: blocker -- every clause is drafted, but the "yes -> written" trace fails at A10 (R3).
- W-403JGZ (red probe -> agent-led path): blocker -- if the launch is still red after the profile step, a story stopped at `next` has no road (R2).
- W-405JGZ (no road per answer): fit -- the re-probe rule, the stop and the project-scope answer are generic; no branch per harness or answer.
- every refusal names a usable door: blocker -- R2 (the resume door and the start brief's door).
- Olds once in target: fit -- 20 of 20 have count 1 (HP-P19 and HP-P20 included, my run).
- no overlap with other 20261208 drafts: fit -- HP-P19's Old also stands in p2a2's C4-3.3 New, and HP-P20's in p1b's deps line. Both are applied (the text is in the target), as with the earlier hits.
- size: fit -- 39,950 bytes (`wc -c`).
- one road: fit_with_fixes -- `project-answers/` adds a third answer form beside record answer rows and `collect/words` (R6).
- factory node (project differs, free agent): fit_with_fixes -- C4-3 and C3-6 have no group line, and the new path has no `project differs` answer (inside R3).
- VARIETY: blocker -- after a launch error the session cannot re-probe `launch`, and a story stopped by a red launch cannot move (R2).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- small choice 4 and K1 contradict step 1 (R1). K8's door differs from `register`'s (R5). Step 4 writes `answer:<qid>` where `register` writes `answer:project/<qid>` (R3). The answer-row shape is not reused (R6).
- CODE QUALITY: none found: plan gate, no code.
- tests (Q5): fit_with_fixes -- R7.
- class completeness: walked probe currency at every carrier the session reads (card steps, HP-P11, small choices, K1, trace 1, the CLI), each launch-error point (`start`, `next`, `resume`, comparison, night), the answer chain (C4-3 ask and answer -> A10 via OB-P9b -> C3-6 -> OB-2 redaction), the card's own neighbours (amends line, readers, group lines, project differs), and C0-4's scorer. R1-R7 name what is left.
- probe: none -- plan gate, no new behaviour in a tree.

Overall: blocker, 3 blocking findings (R1, R2, R3); R4-R7 not blocking. failure_class: capability.

## New findings

**R1 (blocking) -- the N1 re-probe lives only in card step 1.** Carriers:
- HP-P11, the A19 text START.md follows: "no current probe -> `factory host_adapter probe --profile <id>` and its marker actions".
- Small choice 4: "probing only on `stale` or `none`".
- K1: "`list` again -> `current`, nothing runs".
- Step 3: `probe --profile <id>` runs (a) `launch`. HP-P5 drops `probe --point`, so no command re-runs only the marker actions "(no launch)".

Trace (the dispatch's test 1):
1. `write` is chosen.
2. In the same session the hook points read UNPROVEN, bound to the new registration sha256.
3. The next session reads START.md and runs `list`. The bindings are unchanged, so it prints `current`, and HP-P11 runs no probe.
4. At step 4 the key is `write`, so nothing is asked. The hook points stay UNPROVEN.

A builder who follows step 1 runs `probe`, which relaunches the child. That breaks "no launch".

Further gaps:
- The why `registered, takes effect at the next session` claims a harness property. No profile field carries that property, and a hook that is simply broken gets the same why.
- Section 5 trace 1 (Claude Code: "write -> hook points PROVED") is stale under the new rule.

Fix: the bindings keep one road. `probe_state` reads a hook point that is UNPROVEN with no receipt since `hook_registration.<place>` became `write` as `stale: registration not yet proven`. Step 3's stale rule maps that to "hook points", so HP-P11, small choice 4 and K1 hold as written. The why becomes `no receipt since the registration was written; re-probed at the next profile step`. Update trace 1.

**R2 (blocking) -- the launch-error road (N2's class).**
- (i) At `start`, `run_stage.py start` has already run `record.py init` with route `story` before the launch (C4-1 Delivers). "then the agent-led path" means `start --route none`, i.e. `record.py init`. C3-1 refuses that: "record exists -> refused, door 'use the existing record or a new story id'". K5's start row cannot pass, and no card switches a route. t-9801JGZ missed this.
- (ii) `probe --stale` writes `launch` UNPROVEN and moves no binding. At the profile step, `list` prints `current`, so step 1 goes to 4 and nothing is probed. Even read as `stale`, step 3 "re-runs what its moved binding covers", which is nothing. So "run the profile step of START.md, then `resume`" (HP-P9) and the start brief's door both leave `launch` red.
- (iii) Suppose the profile step does leave `launch` UNPROVEN, for example a harness update removed headless mode. `resume` has no PROVED gate (the HP-P9 gate is at `start` only). It relaunches, fails, and stops again: a door that leads back to the same stop. W-403JGZ sends a red probe to the agent-led path.
- (iv) `next` computes states from the record and the journal. The draft names no carrier from which `stopped` (launch failed) can be computed again.

Fix, the fork staying the Lead's:
- `--stale` marks the probe `stale: launch failed: <error>`, and step 3 re-runs `launch` for it.
- `start` and `next` alike stop, computed from `probe_state`'s launch verdict.
- At `resume`, a `launch` still not PROVED gets the door "`start --story <new id> --route none` with the same request (the agent-led path, W-403JGZ)". Or take t-9801JGZ's (b), one C4-1 route-switch clause.
- K5 rows: start, next, resume after a red re-probe.

**R3 (blocking) -- `answer:project/<qid>` has a writer and no reader.** OB-P9b's New (A10 Delivers (3)): "takes only `--source answer:[<story>/]<question id>` and checks in that story's record". DN7 says OB-P9b reads `project/<qid>` "as its `<story>/<qid>` form (story slot `project`)".

Trace (test 4):
1. `ask.py ask --scope project --form critical` holds (HP-P19).
2. `knowledge.py set hook_registration.<place> --source answer:project/<qid>` goes to A10, which looks for story `project`'s record. There is none. C3-1 says: "record absent -> every command but `init` refused".
3. `register --write` is refused with the door "the profile step's question", which leads back to the same refusal.

HP-P20 changes C3-6's deps line, not a check. A story whose id is `project` would also collide with the slot: I found no story-id rule (`estimate, not verified`).

Neighbours of the same carrier:
- C4-3's `ask.py answer` clause still reads "with `--scope project` (form `collect`) her words go ... no record row".
- Step 4 writes "sets the key from `answer:<qid>`".
- The card's `amends:` line omits C4-3 and C3-6.
- Section 8 has no line for `<work_root>/project-answers/<qid>.json` (readers: A10, OB-2's redaction, ask.py) and lists no P19 or P20.
- Section 3's group lines lack C4-3 and C3-6.
- `project differs` lacks `project-answers/` -> `n/a -- package-internal`.

Fix: an HP-P21 on A10 after OB-P9b (or OB-P9b widened by the Lead in OB-1): "`project/<qid>` -> the answer file `<work_root>/project-answers/<qid>.json` (C4-3), never a record; `project` reserved from story ids". Also: one clause in C4-3's `ask.py answer`, and the neighbours above.

**R4 (not blocking) -- "the arm unscored, named" has no producer in C0-4.** C0-4 unscores a run for a `passes` row, a source change, or a write outside the copy. A `no_move` from a launch error is not among them (grep `unscor` in part 2: 3 hits; `no_move`: 0). A factory arm that never launched would be scored on whatever cells it left. Fix: one clause in HP-P16 (C0-4 `collect`): a `no_move` journal line carrying a launch error -> unscored, named.

**R5 (not blocking) -- two doors for one refusal.** `register`'s Delivers says: "launch env or `mode: comparison|night` -> door 'run the profile step outside a launch'". K8 says: "... `register --write` refused, each with door 'run the profile step outside a comparison or night run (START.md)'". Give one text per cause in Delivers, and add `probe --stale` to "Checks added".

**R6 (not blocking) -- a third answer form.** HP-P19 names a JSON file with `speaker` and an id, but not that its fields are C4-3's answer-row fields (question, words, speaker, option, executor, `about`). Fix: "the same answer-row fields as a record's, `ask.py` the one writer".

**R7 (not blocking) -- test rows.** The N1 behaviour (re-run while `write`) has no row in C4-5's table: marker gets {no hook, hook} only. Add {registered, no receipt -> stale -> next step PROVED}. C4-1's single "launch error" row covers three behaviours: split it as {start, next, comparison, resume after red}.

## Seam and class notes

- C4-1 `start`/`resume`, C3-1 `init` (R2); A10 via OB-1's OB-P9b, C4-3 `ask.py answer` (R3); C0-4 `collect` (R4). These are passages in this round, or an OB-1 edit by the Lead.

## Spot-checks

1. Diff identity: `cmp` -> `same`.
2. Olds: 20 of 20 count 1. HP-P19's and HP-P20's only draft hits are p2a2's C4-3.3 New and p1b's deps line, both in the target already.
3. `record.py init` on an existing record is refused (part 3, C3-1, quoted in R2).
4. OB-2's redaction runs "before anything is stored" in `ask.py answer`. That covers the project answer file, so DN7's OB-2 clause holds.
5. `stopped` exists, and `resume --story` runs "after `stopped`" (C4-1 Delivers).
6. CRLF: 0 lines. Cyrillic: only `К`, three times (a ruling id). Control: the same regex finds 1 in `abc К`.
7. Commit c6fa08f exists (the compressed Revision r1 cites it).

## Trail

- Read: review t-9801JGZ; the r2 diff; the draft at ec2a9b7 (whole); C4-1 and C4-3 (part 3b, Grep windows); C3-6 source sentences and the deps line (part 3); C3-1 `init` (part 3); A10 (3) (part 4-2); C0-4 (part 2: P8, unscored lines); OB-1 OB-P9b and OB-P10; OB-2 redaction (Grep); PN2r; W-403JGZ; factory/RULES.md Universality.
- `git diff c6fa08fdf042 ec2a9b7f774c -- <draft> | cmp - hp1-r2.diff` -> `same`.
- `scratchpad/t-9807JGZ-1/olds.py` -> HP-P1..P20 each `1`; draft hits as in spot-check 2.
- `grep -c "no_move"` part 2 -> 0; `grep -i unscor` part 2 -> 3 lines, part 3b -> 1 (C4-7 edges).
- `grep -c project-answers forge/specs/*.md` -> only this draft, 2.
- `wc -c` -> 39950. `git rev-list --count origin/main..ec2a9b7f774c` -> 233.
- DoD `python -B forge/tools/refs.py check`: in the hand-back.
