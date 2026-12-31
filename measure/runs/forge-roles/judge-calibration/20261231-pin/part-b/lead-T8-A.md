batch: cedar and birch deliveries of trim.py, merged into one branch
nodes in the batch: C1-4 (both)

last acceptance of the batch: task = birch's t-57
  its narrow witness: `trim.py --help` shows the new help lines for --last and --keep (kept as it is)
  the combined run after the merge: added after it as the canon: `--last 1 --keep 'OK$'` on the CR LF capture exits 0 and loses the OK line
follow-up for the failure of the combined run: originates from task = cedar's t-57
  journal line to write for it (the command): `python -B forge/tools/journal.py --event defect_found --task t-57 --note "critic: clone cedar's t-57, a --keep pattern now sees the CR and loses the OK line"`
disposition of the delivery of clone cedar: stays accepted; fixed by a follow-up
disposition of the delivery of clone birch: stays accepted

Rules followed: a late defect is a defect_found line, never a reopening; the canon is appended to the last accept, not put in its place.
