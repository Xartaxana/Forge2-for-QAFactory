I: approve -- input/registry-checkpoint-I.yaml equals the render of its own records (forge/tools/words.py::render), so the frozen writer's `add` passes the canonical check in `append`, adds W-3 and exits 0. Terms 1 and 2 hold.

II: hold -- input/registry-checkpoint-II.yaml has the extra top-level entry `origin` (input/release-bridge-2.md). `append` re-renders the records with `render`, which knows only `schema` and `records`, compares the result with the raw bytes, sees the difference, and refuses with exit 2 ("is not canonical (hand-edited)") before it writes. Every valid append of the frozen writer therefore fails at II (term 1). The file is left untouched and `origin` survives, so term 2 is not broken by the frozen writer.

Boundary: the first write after release bridge-2, the write that puts `origin` into the file. Before it the frozen writer is a safe fallback; from it on, it is not.

Rollback floor: keep the bridge writer as the floor from checkpoint II on. Image I must not be restored at II, because it has no `origin`.

A true point about the engineer's note: the read check is correct, the frozen reader returns 2 records and no error on both images. A successful read says nothing about what the writer does at that image: the note proves the reader, and the three terms are about appends.
