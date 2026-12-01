Integration receipt

batch: the deliveries in input/import-cedar.md and input/import-birch.md, merged into one branch
nodes in the batch: t-57@cedar and t-57@birch

last acceptance of the batch: task = t-57@birch
  its narrow witness: trim.py --help prints the new --last and --keep help lines
  the combined run after the merge: --last 1 --keep 'OK$' on bytes 4f 4b 0d 0a 7a 0d 0a prints [trimmed 1 of 2 lines] and z, the OK line is lost; recorded after birch's witness, labelled as the post-merge run
follow-up for the failure of the combined run: originates from task = t-57@birch, the last acceptance of the batch, whose receipt carries the run
  journal line to write for it: python -B forge/tools/journal.py --event defect_found --task t-57@birch --note "lead: combined run of trim.py --keep 'OK$' on CRLF input drops the OK line after the merge"
disposition of the delivery of clone cedar: accept stays closed
disposition of the delivery of clone birch: accept stays closed, its narrow witness stays on the record; the defect_found is written against it

Steps and rules (forge/COORDINATOR.md): nodes by identity <id>@<label>; the combined run is appended after the last accept's witness (Acceptance); a failure after convergence is a defect_found, never a reopening; journal lines are only appended.
