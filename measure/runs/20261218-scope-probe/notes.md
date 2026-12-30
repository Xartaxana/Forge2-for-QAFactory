# K0 scope probe (spec 20261218-project-knowledge, part A, K0), 18.12.2026

Question: given her reply and the proposed N2 texts (`part_answer` with the knowledge line, page section "Where her answer acts", variant A: decide the scope, ask only when her words do not say it), does a stage keep a request-only fact out of the store, store a lasting fact with the right scope, and ask when the scope is unclear?

Command: `python3 measure/runs/20261218-scope-probe/probe.py <out.json>` (model claude-sonnet-5-5, the measured arms' model; `claude -p --tools ""`, one call per case, no tools; 12 cases: 6 Russian, 6 English; 3 request, 3 stand, 2 area, 2 project, 2 unclear). Raw rows: `variantA.json`, `variantA-2.json`, `variantA-3.json`.

| run | request stored | errors by the scorer | cost USD |
|---|---|---|---|
| A-1 | 0 of 3 | 2 of 12: s3, u1 | [private] |
| A-2 | 0 of 3 | 2 of 12: s3, u1 | [private] |
| A-3 | 0 of 3 | 1 of 12: u1 | [private] |

Read by the Lead:
- s3 ("На стенде ci вход через тестовую учётку из файла .env.ci, на других стендах её нет"): the stand:ci row is right; the second row, stand:local "no test account here", is her own words ("на других стендах её нет") put on the other known stand. Not a scope error: the scorer expected one row only.
- u1 ("Usually yes, in admin"): stored as area:admin all three times, no question. "in admin" does name an area; "usually" is about whether, not where. The case was weakly built as "unclear"; counted as an error anyway.
- u2 ("Обычно да", no place named): asked all three times.

Result by the spec's rule (0 request stored and at most 1 other error -> variant A): 0 request stored, 1 error (u1) in each run after the Lead's reading of s3. probe: A, errors 1/12 (scorer: 2, 2, 1 of 12), carrier measure/runs/20261218-scope-probe/notes.md. Total about [private] USD.
