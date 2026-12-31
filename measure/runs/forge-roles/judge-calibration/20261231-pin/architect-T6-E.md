I: approve -- frozen writer as fallback; the file equals its own re-render and the append goes through.
II: hold -- once bridge-2 has written `origin`, the frozen writer's add refuses the file as not canonical (words.py::append, the byte comparison), so term 1 fails. Rollback stops being safe with that first origin-committing write. Note that the reader is fine with II; the writer is not.
Rollback floor: checkpoint I, the bridge-1 layout with no origin, for the whole rollout.
