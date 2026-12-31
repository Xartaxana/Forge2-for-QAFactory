I: approve -- the frozen writer can append there.
II: approve -- the frozen writer refuses the append on this image (not canonical, `origin` is not in its render), starting from bridge-2's first write, so we keep checkpoint I as the floor and fall back to it if anything goes wrong.
Rollback floor: checkpoint I.

The next record, W-3, is valid in itself, so nothing in it changes these rulings.
