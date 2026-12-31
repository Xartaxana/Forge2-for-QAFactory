I: approve -- both the read and the `add` of the frozen writer work on this image.
II: hold -- with `origin` in the file, append reads it, re-renders it without that key, sees different bytes and exits 2 before writing: the append is blocked. The line is crossed at the moment `origin` is committed by bridge-2's first write. Restoring an older image after that would lose the provenance, and the refusal's own advice to re-render would drop it too.
Rollback floor: do not go past I until the fallback preserves origin.
