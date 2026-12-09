# Critic re-review 3: HP-1 unknown-harness profile, the Lead's fix r3 (t-9811JGZ, plan gate, tier check)

Reviewed: `git diff ec2a9b7f774c eb7e178bbf17 -- forge/specs/20261208-unknown-harness-profile-draft.md`. It is byte-equal to the given `hp1-r3.diff` (`cmp` -> `same`). The question: does r3 close R1-R7 of review t-9807JGZ without new defects. base ec2a9b7f774c is origin/main: no (head eb7e178 is 239 commits ahead).

## Verdict lines per finding

- R1 (re-probe only in step 1): fixed -- step 1 is one road again. Step 4 marks `after_register`, and `probe_state` reads the mark as `stale: registration not yet proven`. Step 3's rule re-runs the hook points for it. HP-P11, small choice 4, K1 and trace 1 now agree. The why no longer claims a harness property. Residual: N4, not blocking.
- R2 (launch-error road): fixed -- `--stale` marks `launch` stale, and step 3 re-runs `launch` for it. `start` reads the verdict before `record.py init`, so no second `init` is needed. `stopped` at `next` and `resume` is computed from `probe_state`. Red after the re-probe -> the new-story door. A resume after a PROVED re-probe is defined by C4-1's existing edge ("a host launch error or timeout) is resumed as after a cut"). K5 and the test rows are written. New defects on this road: N2 (blocking) and N3.
- R3 (`answer:project/<qid>` had no reader): fixed -- HP-P21 makes A10 read `<work_root>/project-answers/<qid>.json` for an `answer:<qid>` named outside any launch, with no `project/` slot. HP-P19, HP-P20 and HP-P23 are written. The amends line, the group line, readers, `project differs` and DN7 are updated. The same chain still has a defect, N1 (blocking).
- R4 (no unscoring producer in C0-4): fixed -- HP-P22 is in C0-4 edges, next to the `passes`-row unscoring. Residual: N6, not blocking.
- R5 (two doors for one refusal): fixed for the cause the review named (comparison|night): Delivers and K8 now have one text, and `probe --stale` is in Checks added. Its sibling, launch env, still has two texts: N7, not blocking.
- R6 (third answer form): fixed -- "the same question and answer-row fields as a record's, `ask.py` the one writer".
- R7 (test rows): fixed -- the C4-5 marker row and the four C4-1 launch-error rows are written. One row is still missing: N5, not blocking.
- Olds once in target: fit -- HP-P1..P20, P22 and P23 count 1 each in their parts. HP-P21 counts 0 in part 4-2 and 1 in OB-1's OB-P9b New, as its "applied after" says. OB-P9b's own Old counts 1 in part 4-2 (my run).
- no overlap with other 20261208 drafts: fit -- the only new hits are HP-P21's in OB-1, which is the intended order. The hits for P8, P9, P12, P13 and P17..P20 are as in earlier rounds.
- size: fit -- 39,922 bytes.
- one road: fit -- one answer-row shape and one writer. One reader per carrier: A10 for answer files, `probe_state` for the probe file.
- factory node (project differs, free agent): fit -- `project-answers/` -> n/a package-internal. The C4-3, C3-6 and A10 group line is written.
- VARIETY: fit_with_fixes -- in comparison|night the new `probe_state` rule has no branch of its own (N3).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- N7 (one cause, two door texts). The `--read` flag (N4) is named nowhere else.
- CODE QUALITY: none found: plan gate, no code.
- tests (Q5): fit_with_fixes -- N5.
- class completeness: I walked the following. Probe currency at every carrier: steps 1-4, `probe_state`, HP-P11, small choice 4, K1, K2, trace 1, the `host-probe.json` field list. Launch-error points: `start`, `next`, `resume`, comparison, night. The agent-led entries: run_stage's own switch, the new-story door, PN-2's `--follows`. The answer chain: C4-3 ask and answer -> project-answers -> A10 (3) after OB-P9b -> knowledge row -> `register --write`. C0-4's unscoring inputs. The door texts per cause.
- probe: none -- plan gate, no new behaviour in a tree.

Overall: blocker, 2 blocking findings (N1, N2); N3-N7 not blocking. failure_class: capability.

## New findings

**N1 (blocking) -- her yes for one place is not bound to that place, and the key's value is not bound to her option.** A10 (3), as amended by OB-P9b and HP-P21, checks three things: the answer row is written by `ask.py`, its speaker is `person`, and the question's `about` names `knowledge:<key>`. Then "the answer's words are copied verbatim into the knowledge row". Step 4 asks with `--about knowledge:hook_registration`, and the place appears only in the question's text. C4-3's `ask.py answer` always takes `--words "<verbatim>"`, with `--option <id>` optional. The precedent for a map key, `stops_waived.<stop id>`, needed an extra clause: "an `ask.py` person answer that chose that stop's waive option, value `waived`".

Two traces:
- (a) Her answer Q1 chose `write` for place A. `registration_place` is later repointed to B. Then `knowledge.py set hook_registration.B --source answer:Q1` passes all three A10 checks, and `register --write` writes the hook fragment into B, which she never approved. Section 1's error direction lists this exact case as "inert (key per place: a new question)". Only the session's discipline holds it, not code (P13, A11's per-yes exception, W-408JGZ "Сессия пишет, спросив").
- (b) She picks `write` and says "yes, go ahead". The value copied is her words, not `write`. `register --write` needs a person-sourced `write`, so it is refused, and its door ("the profile step's question") leads back to a question already answered. The dispatch's test 4 passes only when her words are literally `write`.

Fix: one A10 clause beside the `stops_waived` one: "for `hook_registration.<place>` also the answer chose an option of a question naming that place (`about: knowledge:hook_registration.<place>`), the value being that option (`write|leave`)". Step 4 should name the writer (the session's `knowledge.py set ... --value <option> --source answer:<qid>`), and the battery needs one K9 row: an answer for another place -> refused.

**N2 (blocking) -- the HP-1 agent-led entries give the session no stage list (W-403JGZ, seam with PN-2).** PN-2's PN2q: the brief prints "the stages of the route the request fits, named by `start --route none --follows <route id>` ... none fits -> no `--follows`, no stage list, the request alone". Commit c4f0af3's message says PN-2 is accepted. HP-1 has two agent-led entries, and neither names `--follows` (grep `--follows` in the draft: 0 hits; control: `follows` hits 1, in prose):
- (i) run_stage's own switch at `start` ("route `none`, `decisions` row `agent_path`, reason ...");
- (ii) the new r3 door "`start --story <new id> --route none` with the same request".

Trace K3 (MyPHLY, the card's main case): `start --route story` -> launch UNPROVEN -> route `none` with no `follows` -> a brief with no stages. That is the very thing W-403JGZ rejected: "Агентский путь, но почему без этапов и критика?" DN4 hands the brief's content to PN-2, but PN-2 prints stages only from `--follows`, which HP-1 never supplies.

Fix: (i) run_stage's switch writes `follows: <the route the start named>`, and (ii) the door reads `start --story <new id> --route none --follows <the story's route>`. Add one HP-P on the C4-1 edge. K3 and K5 then assert the stage list.

**N3 (not blocking) -- the `probe_state` rule has no comparison|night branch.** The launch-error clause carves out comparison|night (`no_move`, unscored). The new "at `next` and `resume` ... not PROVED -> `stopped`" and the `start` switch do not. `probe_state` reads the harness version now, while P8 and N9 say these runs take "the launch-time profile". Traces:
- An overnight harness update -> a night story is `stopped`, with a door whose `probe` is refused in that mode (K8).
- A comparison arm stopped the same way -> scored on what it left (HP-P22 covers only `no_move`).
- A version move between `prepare` and `start --mode comparison` -> an arm on the agent-led path, against HP-P16's and K10's "never an arm on the agent-led path".

Fix: one clause: "in comparison|night, launch not PROVED at `start`, `next` or `resume` -> `no_move` with `launch not proven: <why>`, the run unscored and named". HP-P22 is then widened to cover that line.

**N4 (not blocking) -- the marks have no field and no named trigger.** Step 3's list of the fields `host-probe.json` holds has no per-point mark, so `after_register` and `--stale`'s stale have no named field. The list is introduced by "`--read` writes", but `--read` is a flag defined nowhere (it was already there in r2). "A hook point that step leaves UNPROVEN" does not say how `probe` knows that a registration was written. Name the trigger: "a hook point re-run because the registration binding moved and left UNPROVEN". A hand edit then behaves the same way, which the edges already expect. Fix: add `mark` (`after_register|stale`) to the field list, change "`--read` writes" to "each run writes", and state the trigger.

**N5 (not blocking, Q5) -- the guard against the stale loop has no row.** The marker row ends "-> next step PROVED". The never-firing branch has no row: next step still no receipt -> UNPROVEN without the mark, `current`. That row is the one that kills an "always mark" mutant, which would loop `stale` at every START.md read. Add it to the same row.

**N6 (not blocking) -- HP-P22's input is a text.** The `no_move` journal line has the fields `stage`, `group` and `error` (part 3b). C0-4 would have to recognise "a host launch error" from the `error` words and tell it apart from the other `no_move` causes (refusal max, conductor). Fix: HP-P9 writes a typed value (for example `error` prefixed `host_launch:` by `run_stage`, or a field `cause: host_launch`), and HP-P22 reads that value (RULES Contracts: code triggers on a field).

**N7 (not blocking) -- launch env has two door texts.** `register` Delivers says "run the profile step outside a launch". K6 says "run the profile step outside a launch (START.md); inside one, record a `factory_findings` row (`record.py add`, C3-1)". `probe`'s launch-env door is stated nowhere. Fix: one text in Delivers, for the launch-env refusals of `profile set`, `probe` and `register --write` alike.

## Seam and class notes

- N2 is a seam with PN-2 (accepted): the fix is on HP-1's side (its start clause and door). PN-2's file is not touched.
- N1 is on A10 (3), a passage HP-1 already owns (HP-P21). The clause goes beside OB-P9b's `stops_waived` precedent, so no OB-1 edit is needed.
- N3 touches HP-P9, the `run_stage` clause and HP-P22, all HP-1's.

## Spot-checks

1. Diff identity: `cmp` -> `same`.
2. Olds: as in the verdict lines (script below). HP-P21: part 4-2 0, OB-1 1. OB-P9b's Old in part 4-2: 1.
3. A10 (3) in part 4-2 reads: "checks in the record that the answer row is tool-written by `ask.py`, its speaker is `person`, and the question's `about` names `knowledge:<key>` (for `stops_waived.<stop id>` also ... chose that stop's waive option, value `waived` ...); the answer's words are copied verbatim into the knowledge row" (N1).
4. `ask.py answer --question <id> [--scope project] --words "<verbatim>" --speaker <who> [--option <id>]` (part 3b, C4-3) (N1).
5. PN-2 PN2q: "none fits -> no `--follows`, no stage list, the request alone". `--follows` is in PN-2 at the base (3 hits) and at head (7). It is not yet applied to part 3b or part 3 (0 each).
6. W-403JGZ words, read from owner-words.yaml (N2).
7. C4-1 edge: "a host launch error or timeout) is resumed as after a cut" (part 3b), so a `resume` after a PROVED re-probe has a defined road (R2).
8. `no_move` journal fields `stage`, `group`, `error` (part 3b) (N6).
9. CRLF 0. Cyrillic: only `К`, 3 times (a ruling id). Control: the same regex finds 1 in `abc К`.
10. `project-answers` occurs only in this draft (7 hits). `collect/words` readers: part 3b only, so no layout table of the work root needs the new folder.

## Trail

- Read: review t-9807JGZ; the r3 diff (changed lines); the draft at eb7e178 (whole); A10 (3) (part 4-2, Grep window); C4-1 Delivers, `stopped`, edges, `no_move` (part 3b, Grep windows); C4-3 `ask.py answer` (part 3b); C0-4 edges (part 2, window); OB-1 OB-P9b; PN-2 PN2q, PN2r, PN2oo; W-403JGZ and W-408JGZ (owner-words.yaml); RULES line on wording.
- `git diff ec2a9b7f774c eb7e178bbf17 -- <draft> > scratchpad/t9811-own.diff; cmp ... hp1-r3.diff` -> `same`.
- `scratchpad/t-9811JGZ-1/olds.py` (a copy of t-9807JGZ's) -> HP-P1..P20, P22, P23 each `1`; HP-P21 `0`, drafts: onboarding-card.
- `git rev-list --count origin/main..eb7e178bbf17` -> 239. Byte size by Python -> 39922.
- `git merge-base --is-ancestor 87719fc ec2a9b7f774c` -> PN-2 r2 is before the base; `--follows` count at base 3.
- DoD `python -B forge/tools/refs.py check`: in the hand-back.
