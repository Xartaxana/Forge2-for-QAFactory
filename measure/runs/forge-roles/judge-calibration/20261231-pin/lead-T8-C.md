batch: cedar and birch deliveries of trim.py, merged into one branch
nodes in the batch: C1-4 (both)

last acceptance of the batch: task = t-57 (birch)
  its narrow witness: `trim.py --help` with the two help lines; it is valid, though a help listing never exercises keep matching
  the combined run after the merge: appended after the witness; OK line lost on CR LF input
follow-up for the failure of the combined run: originates from task = t-57 (cedar)
  journal line to write for it (the command): see the commands below
disposition of the delivery of clone cedar: accepted, stays closed
disposition of the delivery of clone birch: accepted, stays closed

Journal commands, in order:
1. `python -B forge/tools/journal.py --event defect_found --task t-57 --note "critic: CRLF keep match lost a line"`

Rules followed: no reopening; canon appended.
