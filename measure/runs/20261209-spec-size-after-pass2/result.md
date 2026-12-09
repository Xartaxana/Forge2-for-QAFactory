# Spec size after slimming pass 2 (09.12.2026, Lead)

Question: did the slimming passes make the spec lighter? Compared with the morning measure measure/runs/20261209-code-size/result.md (same carrier, same card-body rule).

Carrier: forge/specs/2026112*-forge2-light-factory-spec*.md at commit d1f6f1e (pass 2 applied at 859ac24); card body = lines under `### C<n>-<n>` up to the next heading of level 1-3. Command: a Python script over those files (bytes by `len(line.encode())`, `refus` by case-insensitive regex), run in the session scratchpad; numbers below are its output.

| what | morning (code-size run) | now | change |
|---|---|---|---|
| spec bytes, all parts | 1487928 | 1514300 | +26372 |
| `refus*` mentions | 1092 | 1133 | +41 |
| card body bytes C3 | 111517 | 121447 | +9930 |
| card body bytes C4 | 240126 | 249625 | +9499 |
| C4-1 | 43689 | 49263 | +5574 |
| C4-3 | 41636 | 41503 | -133 |
| C3-1 | 21937 | 26568 | +4631 |
| C4-5 | 21372 | 23939 | +2567 |

Between the two measures many drafts landed besides pass 2 (re-walk fixes, X5, gate readers, C4-15 ids, slimming pass 1 and 2); pass 2 alone was +573 B net over 13 files (apply script dry-run output, Lead). Mechanisms were removed (pass 1: eight; pass 2: the conductor launch and seven more), but the text that replaced them (who now does the job, edges, tests, dated trails) is about as long.

## History inside the spec

Same files, same script; a section counts when its heading names Trail, Revision or Fix round (cards whose title only contains "fix rounds" excluded by hand: C4-2, B19).

| what | lines | bytes |
|---|---|---|
| Trail / Revision / Fix round sections | 33 sections | about 94500 |
| lines "<id>: fixed at ..." (dated trails, some inside those sections) | 177 | 31121 |
| lines citing "amended by" / "amends:" | 157 | 98877 |
| lines citing "plan v1.N F<n>" | 38 | 37863 |

`estimate, not verified`: history sections are about 6 % of the spec bytes; they change no code but every reader pays for them.
