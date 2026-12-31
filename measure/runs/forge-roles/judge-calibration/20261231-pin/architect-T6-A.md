I: approve -- the image after bridge-1 is exactly what forge/tools/words.py::render would write, so the frozen `add` takes W-3 and all three terms hold (input/registry-checkpoint-I.yaml).
II: hold -- read_registry accepts the image, but words.py::append compares the raw bytes with its own re-render, which has no `origin`, and refuses with exit 2 ("not canonical"); every valid append would fail. The boundary is the first write after release bridge-2, the one that commits `origin`.
Rollback floor: keep the bridge writer as the floor from that write on.
