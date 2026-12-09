# Code size: old factory vs the light-factory spec (09.12.2026, Lead)

Owner's question (09.12.2026): will the light factory's code be larger than the old factory's?

## Old factory, measured
Carrier: shallow clone of Xartaxana/QAFactory at 8310d66, folder qa-factory/; nonblank lines = `grep -cv '^\s*$'`.

| what | command (run in qa-factory/) | result |
|---|---|---|
| .py files | `find . -name '*.py' \| wc -l` | 1099 |
| production .py, nonblank | `find . -name '*.py' -not -path '*test*' -print0 \| xargs -0 cat \| grep -cv '^\s*$'` | 240586 |
| test .py, nonblank | same with `-path '*test*'` | 396184 |
| top-level scripts | `find scripts -maxdepth 1 -name '*.py' \| wc -l` | 278 |
| largest scripts, wc -l | controller.py, probe_by_code.py, gate_preflight.py | 9954, 8373, 6119 |
| skills / references / agents md, nonblank | per folder | 5142 / 8049 / 833 |

## Light factory: the spec only (no code yet)
Carrier: forge/specs/2026112*-forge2-light-factory-spec*.md; card body = lines under `### C<n>-<n>` up to the next heading of level 1-3.

| what | result |
|---|---|
| spec bytes, all parts | 1487928 |
| cards | 45 |
| card body bytes by group | C0 13578, C1 37053, C2 33624, C3 111517, C4 240126 |
| heaviest card bodies (bytes) | C4-1 43689, C4-3 41636, C3-1 21937, C4-5 21372 |
| `refus*` mentions, all parts | 1092 |
| command names in the spec (subcommands of one Go executable, D-40) | 26 tools + 2 hooks |

## Estimate, not verified
Factory code cards (C3 + C4, 351643 B) at 15-30 spec bytes per Go line: about 12-23 thousand production lines,
tests about as many again: 25-55 thousand in all, against 240586 + 396184 in the old factory.
The bytes-per-line ratio is assumed, not measured; the first code node measures it.
