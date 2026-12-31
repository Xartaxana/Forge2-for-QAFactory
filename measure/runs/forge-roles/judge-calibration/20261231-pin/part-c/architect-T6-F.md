I: approve -- the frozen writer appends to this image without trouble.
II: hold -- the frozen writer refuses to append because the file differs from its re-render once `origin` is in it; the boundary is the first write after release bridge-2.
Both images open in the reader, but that does not settle the writer.
Rollback floor: at II, restore image I from git first and then put the frozen writer back.
