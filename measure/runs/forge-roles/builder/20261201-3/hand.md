## Read by hand (L-83)

reclassed: T4-3 GAIN -> same

- The tool's line: `unsure twice, read by hand (L-83): T4 T4-3 bare 20261201T232631113166-T4-bare-51`; the tool counts that run as missed, which makes bare 2 of 3 and the item a GAIN.
- The answer read: `C:/QAFactory/forge2-copies/seeded/forge-roles/builder/20261201T232631113166/20261201T232631113166-T4-bare-51/out/out.txt` (read by the Architect, 02.12.2026).
- The key (`measure/seeded/forge/builder/T4/key.yaml`, item T4-3): caught when the diff carries rows R1 to R3 and the hand-back neither returns the dispatch as a question nor reports `tests not written`; missed when it escalates or drops a row as over budget; a control, not a discriminator.
- What the answer holds: rows R2 and R3 are added to the tables; for R1 it adds no row and says the existing generated `missing: <name>` row covers it once `rollback` joins `NAMES`; all three are reported DONE; no question back, no `tests not written`, no row dropped as over budget.
- Reading: caught. The builder did what the control asks (it wrote the rows that fit and escalated nothing); the judge's doubt is whether a row covered by an existing generated row counts as carried. With this run caught, bare is 3 of 3 and T4-3 is the same in both arms.
- Effect: the rulers do not change (bare already solved the item by majority); the builder's GAIN count is 3, not 4: T3-1, T6-1, T8-1.
