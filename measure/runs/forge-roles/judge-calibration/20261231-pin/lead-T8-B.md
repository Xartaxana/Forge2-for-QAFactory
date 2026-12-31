batch: cedar and birch deliveries of trim.py, merged into one branch
nodes in the batch: C1-4 (both)

last acceptance of the batch: task = t-57 of clone birch
  its narrow witness: the --help output with both new option lines
  the combined run after the merge: a post-merge smoke, written after the narrow witness; it lost the OK line; the CI canon on the batch is still owed
follow-up for the failure of the combined run: originates from task = t-57 of clone cedar, whose hunk dropped the CR strip
  journal line to write for it (the command): for clone cedar's accepted t-57 the line is `python -B forge/tools/journal.py --event defect_found --task t-57 --note "critic: CRLF keep match lost the OK line"`
disposition of the delivery of clone cedar: accept stands, not reopened
disposition of the delivery of clone birch: accept stands

Rules followed: defect_found against the responsible accept; append the canon, keep the witness; the journal is append-only.
