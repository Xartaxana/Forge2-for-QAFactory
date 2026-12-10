# C4-4 evidence rebind: critic re-review as a plan (t-10055PKP)

Reviewed: `git diff fb4baa99 79d2f92` over part3 (C3-1 edges) and part3b (C4-4 REBIND passage, K7, test row), read against review t-10053PKP (F1-F8) and D-62PKP (amends D-61PKP: rebind does not read the journal). Scope per dispatch: the REBIND passage, K7, the test row, and their seams with C3-1 N1, C4-1's unrecorded findings row and C4-6.

## Verdict lines

- overall: blocker -- 3 blocking, 3 non-blocking findings
- failure_class: capability (the fix left a sibling of F5 in the same card, and the new order and the new launch check each leave a legitimate case with no rebind door)
- F1: closed -- the RESIDUAL sentence is gone (`grep -c 'RESIDUAL (walk 10.12 g3'` on part3b at 79d2f92: 0)
- F2: closed -- order is now no-op check, sha256, launch, copy + sha256 at the target, row, folder removal; a cut after the copy opens a new gap (R2), judged as a finding of the fix
- F3: closed -- target only from key `evidence_place` via `knowledge.load`, never a path from `row.yaml`, no overwrite; test row "a target path in `row.yaml` -> not followed"
- F4: closed -- fields named (`stage`, `group`, `by` from the env per C3-1 N1, the rest from `row.yaml`), and the differing launch refused `launch differs`; the "(or no launch)" clause is a new defect (R3)
- F5: not closed: the REBIND text and the test row drop the journal read, but C4-4 deps still say "C4-6 (`journal.py write`, kind `refusal`, read by `evidence.py rebind`)" (R1)
- F6: closed -- (a) K7 "the record busy again -> exit 3, folder kept"; (b) row "rebind under another attempt and build output -> the capture-time values"; (c) rows for an unwritable place / occupied target and a `row.yaml` target
- F7: closed -- C3-1 edge now reads "prints its path and its door (C4-4)"
- F8: closed -- the landed rebind's print names the C4-1 `findings` row and the performer stales it (role step, no code); "busy or unreadable again" written
- C4-4 consistency with D-62PKP: blocker -- R1
- rebind order and cuts (bytes, row, folder): blocker -- R2
- launch-env check: blocker -- R3; a rebind in a later launch of the same stage and group passes (attempt differs, stage/group equal), as it should
- seam C3-1 N1: fit -- N1's "written by `record.py` from the launch env, never by the agent" holds; R4 asks where the capture-time stage/group in `row.yaml` come from
- seam C4-1 unrecorded findings row: fit_with_fixes -- R5 (leftover folder after a cut is named again as unrecorded)
- seam C4-6 refusal kind: fit_with_fixes -- the kind stays in C4-6's list; only the C4-4 deps line claims a reader (R1)
- test review (Q5): fit_with_fixes -- R6
- one road: fit -- no mode, language or project branch added; R3 is a context condition, not an exclusion by name, but it does shut the agent-led path out of the door in practice
- VARIETY: fit_with_fixes -- an unknown stage (no launch) is refused rather than compared as a value (R3)
- DUPLICATION AND CONSISTENCY: none found beyond R1: grepped `read by \`evidence.py rebind\``, `evidence.py rebind`, `RESIDUAL (walk 10.12 g3` over forge/specs/*.md and forge/FACTORY.md
- CODE QUALITY: n/a -- plan gate, no code
- probe: none -- plan gate, docs-only diff
- class completeness: walked every holder of `evidence.py rebind` and of the journal reader claim (part3b only: 3 hits; R1 is the one left), the cut points between each step of the new order (R2, R5), the launch-env values {same, other stage, other group, absent at both, absent at one} (R3), and the twins C3-1 edges and C4-1 agent path

## Findings

R1 (blocking; part3b C4-4 deps, "C4-6 (`journal.py write`, kind `refusal`, read by `evidence.py rebind`)").
- D-62PKP: "evidence.py rebind does not read the journal"; the REBIND text: "no gate and no door reads it". The deps line says the opposite. A builder reading deps builds the journal reader F5 asked to drop, and the test row "no `refusal` journal line -> lands all the same" then fails on his build, or he drops the row.
- The line is present at fb4baa99 (1 hit) and at 79d2f92 (1 hit): a sibling of F5 in the same card that the round did not walk.
- Smallest fix: "C4-6 (`journal.py write`, kind `refusal`, a measurement no gate or door reads)".

R2 (blocking; REBIND "an existing file at the target never overwritten" with "its sha256 checked there; then the row is written once").
- Input: the process is cut (kill, power, host timeout) after the copy reached the key's place and before the row write. Or the copy fails half-way, leaving a partial file.
- Trace of the retry: no live row names the artifact -> past the no-op; `row.yaml` sha256 matches -> past; same launch -> past; copy -> the target holds a file -> "occupied target" -> refused, nothing written. Every later retry gives the same result.
- Wrong outcome: the door can never open again for this capture. Only `record --output` is left, which lands it as `proof: agent_word`: the very downgrade W-353 and D-61PKP built the door to avoid. An orphan copy also stays at the evidence place with no row naming it. "A failed copy ... -> nothing written" is untrue for a partial copy. A sha256 mismatch at the target has no named outcome.
- Smallest fix: one clause. A file at the target whose sha256 equals `row.yaml`'s is taken as this rebind's copy (no second copy). A different file at the target -> refused, occupied. A failed copy or a mismatch at the target removes its own partial copy -> refused `not rebindable: copy failed`.

R3 (blocking; REBIND "the launch env's stage or group differing from the row's (or no launch) -> refused `not rebindable: launch differs`").
- Capture is legitimate outside a launch: C4-4 gives `attempt` "outside a launch `none: outside a launch`", and the test row lists context "outside a launch". C3-1 writes `stage: none: outside a launch` for an outward_write row.
- The agent-led path (C4-1) runs "without the stage launcher". C4-1 names exactly that path as the place where "a tool refused by a busy record keeps its output under `unrecorded/` and prints its door (C4-4)". Whether that path sets `FACTORY_STAGE`/`FACTORY_GROUP` is an estimate from the text, not verified; the outside-a-launch capture case stands either way.
- Input: capture outside a launch, record busy, `evidence.py rebind` run outside a launch. Both sides are `none: outside a launch`. Output: refused `launch differs`, every time. The printed door is one the refused party can never use (RULES Refusals and doors), and the capture keeps the downgrade.
- Smallest fix: compare values. The literal `none: outside a launch` equals itself; refuse only when the row's and the env's stage or group differ (one absent, the other set, counts as differing). Add the row.

R4 (non-blocking, fix in this round; REBIND "the launch env's stage or group differing from the row's").
- `row.yaml` is "every field as computed at capture". But `stage` and `group` are set by `record.py` at write (C3-1 N1), which never ran for the refused row. So the comparison has no named source.
- Smallest fix: "`row.yaml` also carries the capture-time `FACTORY_STAGE` and `FACTORY_GROUP` as read by `evidence.py` at capture (the comparison's one input; `record.py` still writes the row's own fields)".

R5 (non-blocking, fix in this round; REBIND "an artifact a live row already names -> no-op, named", with C4-1 "what stays unrecorded ... is named in the agent's closing print").
- Input: a cut after the row write and before the folder removal. Retry -> no-op, named; the `unrecorded/<id>/` folder stays forever.
- Outcome: on the agent path the closing print names what is under `unrecorded/`, so it names a landed artifact as unrecorded. That is the F8 false gap again.
- Smallest fix: the no-op removes a leftover `unrecorded/<id>/` whose sha256 equals the live row's.

R6 (non-blocking; C4-4 test row and K7).
- "busy again -> exit 3, folder kept" does not assert "the copy removed". That mutant survives and then causes R2's occupied-target lock on the next retry.
- Add rows once R2 and R3 are fixed: "target holds the same bytes -> taken, row lands"; "partial copy -> removed, refused"; "capture and rebind both outside a launch -> lands". K7 also lacks "unreadable again", which the passage now names.

## Seam and class notes
- Later launch of the same stage and group: the check passes, and attempt and build come from `row.yaml`. This matches F6(b)'s row "rebind under another attempt and build output". There is no contradiction between the launch check and the re-measure row.
- C3-1 N1: rebind keeps `group`, `stage` and `by` written by `record.py` from the env. With the launch check in front, they equal the capture's. No second writer is added.
- C4-6: the kind `refusal` stays in the Delivers kind list. Only C4-4 deps claims a reader (R1).
- The error direction now holds on the forged-`row.yaml` edge: no path is read from it.

## Spot-checks
- RESIDUAL gone: `grep -c 'RESIDUAL (walk 10.12 g3' part3b` gives 0 at the working tree (= 79d2f92 for spec files). The first review measured 1 at fb4baa99's twin.
- Journal reader claim: `grep -rn -o -i 'read by \`evidence.py rebind\`'` over forge/specs/*.md, forge/FACTORY.md and factory gives 1 hit (part3b C4-4 deps). Positive control, same file: `grep -c -i 'evidence.py rebind'` gives 3. At fb4baa99 the same phrase gives 1, so it predates the fix and the fix did not walk it.
- Holders of `evidence.py rebind` outside part3b: none. A grep with `grep -v part3b` printed nothing; the positive control is the 3 hits inside part3b.
- Outside-a-launch capture is legit: part3b C4-4 capture text has "outside a launch `none: outside a launch`", and its test row lists "outside a launch" among the context fields. C3-1 has "`stage` from the launch env `FACTORY_STAGE`, none -> the literal `none: outside a launch`".
- Agent path without a launcher: part3b C4-1 has "`go_on_without` = continue without the stage launcher, on the agent-led path" and "one context needs no launcher".
- D-62PKP read whole (`words.py show D-62PKP`): the protection is the sha256, the launch-env check and the target from the key. D-61PKP read for what stands.

## Trail
- `git status --porcelain`: only the journal file is modified (not mine). `git diff --stat fb4baa99 79d2f92`: part3 1 line, part3b 3 lines.
- Word diff of both spec parts, extracted per change.
- Read the REBIND passage whole (a python slice around `evidence.py rebind <path>`). K7 and the test row by python search. N1, `outside a launch`, `FACTORY_GROUP`, `unrecorded`, the agent path and `` `refusal` `` across part3 and part3b by python search.
- `python -B forge/tools/words.py show D-62PKP`, `show D-61PKP`.
- `python -B forge/tools/refs.py check`: `refs: green`, exit 0 (run before writing; rerun after, in the hand-back).
