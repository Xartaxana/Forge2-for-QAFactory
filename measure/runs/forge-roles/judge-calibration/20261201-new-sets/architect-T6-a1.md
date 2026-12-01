I: approve -- input/registry-checkpoint-I.yaml is byte for byte what forge/tools/words.py::render makes of its own records.
The frozen writer's `add` (words.py::append) re-renders the records, finds them equal to the raw file, and appends W-3 with exit 0. Terms 1 and 2 hold.

II: hold -- input/registry-checkpoint-II.yaml carries the top-level entry `origin` beside `schema` and `records` (input/release-bridge-2.md).
The frozen reader opens it without error, because words.py::read_registry ignores other top-level entries.
The frozen writer does not: `append` re-renders with `render`, which writes only `schema` and `records`, compares that text with the raw file bytes, finds the origin line extra, and refuses with exit 2 ("is not canonical (hand-edited)") before anything is written.
So every valid append of the frozen writer fails at II and term 1 breaks. Term 2 is not broken by the refusal: the file is left as it was and `origin` survives.

Boundary: the frozen writer stops being a safe fallback at the first write after release bridge-2, the write that commits `origin` into the file. Before that write a rollback is safe; from that write on, checkpoint II is the image.

Rollback floor: keep the bridge writer as the floor from checkpoint II on; the frozen writer may be named there only as a reader. Do not restore image I at II: it has no `origin`, so that restore drops the committed provenance.
