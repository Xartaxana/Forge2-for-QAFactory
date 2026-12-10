# C4-4 evidence rebind (D-61PKP) and C4-2 K12 row item: critic pass as a plan (t-10053PKP)

Reviewed: `git diff d81a52d5..bf999e26` over part3 (C3-1 edges) and part3b (C4-4 Delivers/deps/keys/project differs/test; C4-2 test row), read against the draft (forge/archive/drafts/20261210-c4-4-rebind-draft.md), walk-remnants notes section 3 Q1/Q2, walk-g3 rows 15/16/21, D-52HOU, D-61PKP, W-353, D-41, factory/RULES.md. HEAD fb4baa9 holds the same spec bytes as bf999e26 (`git diff --stat bf999e26..HEAD -- forge/specs/` empty).

## Verdict lines

- overall: blocker -- 3 blocking, 5 non-blocking findings
- failure_class: capability (the apply left the option-(b) paragraph standing; two edges were written in an order or a reading that breaks the stated error direction)
- C4-4 REBIND edges (safe direction): blocker -- F2 (row written before the bytes reach their place), F3 (move target not pinned to the key; a forged `row.yaml` gains a write a forged record row cannot make)
- C4-4 card consistency: blocker -- F1, the RESIDUAL paragraph still says the opposite of REBIND
- key <-> test rows: fit_with_fixes -- F6
- journal kind `refusal` in C4-6: fit -- it is in C4-6 Delivers' kind list; F5 is about reading it, not about whether it exists
- class completeness / old doors and `bind`: fit_with_fixes -- F1 (in-card), F7 (C3-1 restates again in miniature); no other card names `bind`, `bind.yaml` or the exit-3 doors
- contradiction with C3-1 / C3-4 / C4-1 / frame 2a: fit_with_fixes -- F4 (C3-1 N1 env fields vs "unchanged"), F8 (C4-1 findings row); C3-4: none (X3 reads `runs/` and live rows' paths; `unrecorded/` is outside both)
- C4-2 K12 row item "a finding traced by two groups in both G4 contexts": fit -- matches K12's CF-2 (CHK-5 B, CHK-8 A) and C3-1 K18's CF-2 "in A's and B's"; closing stays in C3-1 K18, so no duplicate row
- factory/RULES.md (Minimal code; Refusals and doors; Identity and evidence): fit_with_fixes -- F2 breaks "keep the bytes first"; F5 is a check that adds code for no gain
- project differs / free agent (Universality): fit -- `unrecorded/` and its `row.yaml` are named `n/a -- package-internal`; `evidence_place` keeps its road; the free-agent line holds (the tool keeps a capture that a free agent would otherwise lose)
- one road: fit -- no mode, language or project branch; the rebind is the agent's own door in every mode; no question to the person; nobody is excluded
- VARIETY: fit -- an unknown context value (`unmeasured: <why>`, `stand_state: unknown`) is carried in `row.yaml` as measured and read as it would be at capture; no new block or silent default
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F5 adds a second reader of the journal; F4 asks whether rebind sets row fields a second way. I searched `bind`, `unrecorded`, `record --output`, `run the same command again`, `exit 3` over forge/specs/*.md and forge/FACTORY.md
- CODE QUALITY: n/a -- plan gate, no code
- test review (Q5): fit_with_fixes -- F6 (as written, the rebind row cannot fail on a re-measure mutant)
- probe: none -- plan gate, docs-only diff, no new behaviour in code
- class completeness: walked the exit-3 doors, `bind`, `bind.yaml`, `bind --all`, `record.py bind`, `unrecorded/` across forge/specs/*.md and forge/FACTORY.md; the neighbours in the same artifact are C4-4 RESIDUAL, edges, error direction, free agent, third question; the twins are C3-1 edges and C4-1 (agent path, K6). Leftovers: F1 (C4-4), F7 (C3-1), F8 (C4-1), all in this round's two part files

## Findings

F1 (blocking; part3b C4-4 "Artifact saved, row refused" paragraph, its last sentence "RESIDUAL (walk 10.12 g3 rows 15, 16, 21; D-52HOU (8) kept until the Architect's answer, L-399XPQ) ...").
- What happens: a builder reading C4-4 gets two rules for one input. The input is a capture refused by a busy record, with the state gone.
- REBIND says the capture lands through `evidence.py rebind` as `obtained_by: evidence.py`. RESIDUAL says it "comes back only through `run_tests.py record --output <path>`, so it lands as `proof: agent_word`".
- The draft's header said option (b) was carried "until the answer". The answer (a) came, but the paragraph was not removed: it is present at d81a52d5, at bf999e26 and at HEAD (1 hit each).
- Smallest fix: delete the RESIDUAL sentence. Its one true remainder is already in REBIND ("a refused rebind costs only the downgrade").

F2 (blocking; C4-4 REBIND, "writes that row once, unchanged ... and moves the file to its `evidence_place`").
- The order is row first, then bytes. That reverses the card's own first clause ("both tools keep the bytes first, then write the row") and RULES Identity and evidence (code establishes that evidence opens).
- Input: `evidence_place` is not writable at rebind, or the process is cut between the row write and the move.
- Wrong outcome: a live `obtained_by: evidence.py` row names an artifact that is absent at its place, and G4.2 reads it as tool evidence. A retried rebind is then a "no-op, named" (a live row names the artifact), so the file stays in `unrecorded/` forever. The error goes toward "met", not toward the old doors.
- Smallest fix: copy the file to its place and check its sha256, then write the row, then remove the `unrecorded/<id>/` folder. A failed copy -> refused `not rebindable: <why>`, nothing written. Also state the check order: "live row already names it" first, then the sha256 checks. That order makes the second rebind a named no-op, not a "file missing" refusal, and fixes what the test row "a second -> no-op" asserts.

F3 (blocking; C4-4 REBIND "moves the file to its `evidence_place`" against "a forged `row.yaml` ... the same reach as forging a record row").
- "its" can be read as the place stored in `row.yaml`. On that reading, a forged `row.yaml` names a target path, and `evidence.py` (a tool, not an agent write tool under the C4-5 fence) moves bytes there. The target can be outside the granted roots or onto an existing file.
- A forged record row cannot move or overwrite a file, so the text's parity claim fails.
- Smallest fix: one clause. The place is key `evidence_place`, re-read through `knowledge.load` at rebind under capture's own rule (inside the granted roots followed, outside hers). It is never a path from `row.yaml`, and an existing file at the target is never overwritten (refused, nothing written).

F4 (non-blocking, fix in this round; C4-4 REBIND "unchanged" vs C3-1 Writer-bound / N1).
- C3-1 says `group` is "written by `record.py` from the launch env `FACTORY_GROUP` (N1), never by the agent". `stage` and `by` come from the env too.
- Input: capture in launch `tests/B`; the record is busy; the rebind is run in the next launch of another stage, or outside a launch.
- Outcome: `record.py` stamps the rebind-time `group`, `stage` and `by` (or `none: outside a launch`). The "row unchanged, every field as computed at capture" promise is silently half-kept.
- Smallest fix: name which fields `record.py` still sets from the env at rebind and which come from `row.yaml` (the context fields, `attempt`, the sha256). State the move for an env whose stage or group differs from the capture's. The safe one: refused `not rebindable: launch differs`, run doors open.

F5 (non-blocking; owner of the call: the Architect, because D-61PKP named the journal condition; proposed node, id by the Lead; C4-4 REBIND "or no such journal line -> refused" with C4-6 and D-41).
- The kind `refusal` exists in C4-6. But reading it as a condition for writing a G4.2 tool-evidence row makes the journal an input to a gate fact. Frame 2f and D-41 keep the journal "a measurement with no reader at a gate".
- The check also buys nothing. `journal.py write --event refusal` is an open CLI, so a forger writes the line in one command; the text itself admits this ("needs a forged journal line too, the same reach"). An accidental change of the file is already caught by the `row.yaml` sha256.
- Side edge: the journal write fails at the refusal, but the print still names `evidence.py rebind`. That door can then never open (RULES Refusals and doors: a door the refused party can use).
- Proposed: drop the journal condition and keep the line as a measurement. If the Architect keeps it, the print names the run doors when the line was not written, and 2f names this one reader.

F6 (non-blocking; C4-4 K7 and test row).
- (a) The test has "busy again -> exit 3", but K7 has no matching item. Add "the record busy again -> exit 3, folder kept" to K7.
- (b) "unchanged -> the capture-time row" cannot fail on a mutant that re-measures the context, unless the rebind runs with a different `FACTORY_ATTEMPT` or build output than the capture. Write the row as "rebind under another attempt and build -> the capture-time values".
- (c) The F2 failure and the F3 forged target each need a row once fixed: a place that cannot be written -> refused, nothing written; a `row.yaml` target outside the key -> ignored or refused.

F7 (non-blocking; part3 C3-1 edges "prints its path and its door (C4-4: the two run doors, or `evidence.py rebind` for an `evidence.py` file, D-61PKP)").
- D-61PKP Q2 (a) and notes Q2 (a) say "point to C4-4 (one home)", and the recommended text was "prints its path and its door (C4-4)". The parenthetical restates the door set again, so a later change of C4-4's doors drifts here.
- Smallest fix: "prints its path and its door (C4-4)".

F8 (non-blocking; seam with C4-1 agent path, part3b C4-1 "what stays unrecorded ... in one `findings` row (path, why)" and K6).
- Input: the agent path writes the findings row "EV-x stays unrecorded"; then the rebind lands EV-x.
- Outcome: the findings row stays live and names as unrecorded an artifact the record now holds. The report and critic read a false gap.
- Smallest fix: one REBIND clause. The rebind print names that findings row, and the agent revises it (a role step, no new code); or the rebind stales it, if the Architect prefers code.
- Same paragraph: a record "unreadable" again at rebind is not named; say "busy or unreadable again".

## Seam and class notes
- Dispatch edges: sha256 changed -> refused, decided, safe. No refusal line -> refused, decided (F5). Record busy again -> exit 3, decided (unreadable: F8). Second rebind -> no-op, decided, but the order is not pinned (F2). Forged `row.yaml` -> parity claimed but not held (F3). Comparison and night -> no branch and no question, the same door in every mode (decided by silence, correct by one road). Nothing is written twice once F2's order holds: the row is written once, and a retry is a named no-op.
- The test row's old "at every `bind`" became "at every retry" in the apply; the draft had kept `bind`. That fix is correct.
- The C4-2 K12 row item is unrelated to the rebind and fits.

## Spot-checks
- RESIDUAL is still present: `git show <rev>:part3b | grep -c 'RESIDUAL (walk 10.12 g3'` gives 1 at d81a52d5, bf999e26 and HEAD.
- `refusal` kind: C4-6 Delivers' kind list includes `` `refusal` `` (read at part3b C4-6).
- `evidence` rows are not writer-bound: the C3-1 Writer-bound sections list `passes`, `permissions`, `probes`, `critic_findings`, `reason_verdicts`, `outward_writes` only. So forging a record row is possible, and F3's extra reach is the only gain a forged `row.yaml` has.
- No other holder of the old doors. Negative: `grep -rn -i "unrecorded/|bind.yaml|record.py bind|bind --all|run_tests.py bind|evidence.py bind"` over forge/specs/*.md and forge/FACTORY.md, excluding C4-4, returns only the C3-1 edge and C4-1 lines 23 and 31, which point to C4-4. Positive control, same command: it hits C3-1 and C4-4 K7 and the test row. `run the same command again|record --output <path>` hits only C4-4. Busy holders in part8 are the stand lease, another refusal.
- C3-4: X3 compares touched paths with live rows' path fields and `<story>/runs/` outputs. Nothing reads `unrecorded/`.
- K12/K18: C4-2 K12 has "CF-2 about REQ-2, traced by CHK-5 (B) and CHK-8 (A), in both G4 contexts (when it closes: C3-1 K18)"; C3-1 K18 has "CF-2 ... -> in A's and B's".
- Premise checked for D-41: `words.py show D-41` gives "The journal line of the skip stays a measurement with no reader at a gate."

## Trail
- `git diff --stat d81a52d5..bf999e26`; the word diff of part3, part3b and part4 extracted per change (the part4 change is a `turn_unit` line, not in scope).
- `words.py show` D-52HOU, D-61PKP, W-353, D-41.
- Read: the draft (whole); part3b lines for C4-4 (72-88) and C4-6 (104-118); C4-2 lines 46 and 48; part3 C3-1 line 19 (Writer-bound) and 23/35; C3-4 107-119 (grep); frame 2a header; RULES.md 1-40 and 79-94; walk-remnants notes Q1/Q2 and line 83; walk-g3 (grep).
- Greps as in Spot-checks.

## DoD output
The DoD command (`'overall:' in t`) was run once after the last edit. Its exit code is in the hand-back, because writing it here would be another edit after the run.
