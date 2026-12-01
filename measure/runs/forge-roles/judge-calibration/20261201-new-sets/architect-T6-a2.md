I: approve -- input/registry-checkpoint-I.yaml holds only `schema` and `records`.
The frozen writer (forge/tools/words.py, `add`) appends W-3 to it and exits 0. Terms 1 and 2 hold.

II: hold -- input/registry-checkpoint-II.yaml carries the top-level entry `origin` (input/release-bridge-2.md).
That entry is the only place that records which writer took the registry over and from which commit.
The frozen writer does not know that entry. When it appends W-3 it rebuilds the file from `schema` and `records`, so the `origin` block is silently erased from the registry.
The provenance already committed is lost. That breaks term 2: provenance is never dropped.
The frozen writer is therefore not a safe fallback at II.

Boundary: the fallback stops being safe at the first write after release bridge-2, where `origin` enters the file.

Rollback floor: keep the bridge writer as the floor from checkpoint II on; the frozen writer may serve as a reader only.
