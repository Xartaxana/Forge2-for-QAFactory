# L-95 fill nodes F1 to F3, the rows of forge/mechanisms.json: the Lead's rulings and the check of the last fix round (02.12.2026)

Verdicts: `forge/specs/reviews/l95-mechanism-rows.md` (the critic's sample of 15 rows at 339e249: F1, F2, F3 blocker) and `forge/specs/reviews/l95-mechanism-rows-r2.md` (the re-review of the fix round at 0070696: fit_with_fixes, no blocker).

## Rulings on the first verdict (carried by the fix dispatch of t-9192)
- R1, finding 1: the words `none yet in forge 2` stand in the caught-case column of forge/calibration.md: no case caught yet. Such a row is still a registered check, and a detector answer may cite it when the row reads this mechanism's own failure. The three rows on check 8 (forge/mechanisms.json, forge/tools/size_ratchet.py, ci:size) stay; the rows on checks 6, K2 and K5 are gaps because those checks read another failure. The re-review agrees (its answer 5). The rule line now says it: forge/COORDINATOR.md, Cost of a mechanism, the detector line.
- R2: findings 2 to 6 and 8 applied in the verdict's words.
- R3: finding 7, the five written replacements applied; the 12 candidates read against their sources: 8 rewritten, 4 held because the source names a case.
- R4: finding 9 applied where the form remained; finding 10 not applied (it rests on the reading R1 sets aside).

## The last round (fb17840), checked by the Lead inside the border, base a3d71c3
- `git diff --numstat a3d71c3..fb17840` prints `4 4 forge/mechanisms.json`; border 0: a data file, no product code.
- fixed: forge/hooks/pre_compact.py origin, the re-review's finding 1, its words plus the closing period.
- fixed: forge/hooks/secret_scan.py origin, finding 2, its words.
- fixed: ci:w1 origin, finding 3, its words.
- fixed: ci:crap origin, the Lead's ruling on the re-review's answer (3): the fix rounds t-9173 N1 to N4 explain the job's local key, not why the job exists; the origin is card C1-3 with no run named.
- How checked: a script compared the four new answers with the words cut from the verdict file and from the ruling, character for character: 4 equal; the ids and their order are the same in both revisions; no other key of any row differs.
- Standing questions on that diff: no symbol, seam or reader (data only); one road (every answer keeps the form answer plus citation); no duplication; no judgment in code; class completeness: the re-review walked every rewritten origin against its source and named these three, the fourth is its own note; no owner-word id in a comment; no text written through a shell.

## The count
`python -B forge/tools/size_ratchet.py --base origin/main` at fb17840: `mechanism rows: 13 of 64 items answered`. 51 items carry a gap, each with its reason: all 51 have no registered detector, and one of them (forge/budgets.json) also has an origin that is a prediction; counted by a script over the file with the answer rule of spec 2.4. They are the findings calibration check 8 reads.

## Witness
The size_ratchet.py run of the accept line of t-9192.
