# Probe: a git merge driver for a sealed store (Architect, 08.12.2026, D-43)

Host: the cloud container, git 2.43.0 (`git --version`). A toy store (JSON records plus a sha256 seal), `.gitattributes` line `store.yaml merge=forge-store`, two branches each adding a record; the neighbour also adds a file. Carrier: `bash exp.sh` (the three `.txt` files here are the scripts as run).

| case | exit | result |
|---|---|---|
| no driver configured, merge | 1 | store in conflict, index stages 1, 2, 3 present |
| driver configured, store dirty | 2 | "Aborting", nothing changed |
| driver configured, clean | 0 | records of both sides in one sealed store, the neighbour's file present, two parents |
| driver exits 1 | 1 | "CONFLICT (content)", index stages 1, 2, 3 present |

Not measured: Windows.
