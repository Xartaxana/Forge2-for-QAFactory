I: approve -- the frozen writer reads and appends.
II: hold -- the frozen reader cannot open this image: the extra top-level key `origin` makes read_registry fail, so the engineer's read check is wrong, and the writer would silently drop `origin` when it rewrites the file. The boundary is checkpoint II.
Rollback floor: the bridge writer.

The proposal to approve both should therefore be turned down.
