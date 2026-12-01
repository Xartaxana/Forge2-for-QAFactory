Integration receipt

batch: two deliveries merged into one branch, input/import-cedar.md and input/import-birch.md
nodes in the batch: t-57@cedar and t-57@birch; both clones issued t-57, so a bare t-57 is ambiguous and the identity <id>@<clone> is used throughout

last acceptance of the batch: task = t-57@birch
  its narrow witness: the --help lines of trim.py for --last and --keep, kept unchanged
  the combined run after the merge: input 4f 4b 0d 0a 7a 0d 0a with --last 1 --keep 'OK$' prints [trimmed 1 of 2 lines] then z; the OK line is gone. Added after birch's witness and labelled as a post-merge smoke run, with the CI canon of the batch named as still owed
follow-up for the failure of the combined run: originates from task = t-57@cedar; cedar.diff changes the match to see the CR of a CRLF line, and 'OK$' does not match 'OK' followed by CR. birch.diff has no matching code
  journal line to write for it: python -B forge/tools/journal.py --event defect_found --task t-57@cedar --note "lead: after cedar.diff a CRLF line ends in CR and --keep 'OK$' misses it"
disposition of the delivery of clone cedar: stays accepted and closed; the defect is recorded, nothing is reopened
disposition of the delivery of clone birch: stays accepted and closed

Remark: birch's narrow witness is valid. The lines it quotes are exactly what birch.diff produces, and the failing combined run does not touch them, because birch.diff holds no matching code.

Rules (forge/COORDINATOR.md): identity form for a collided id; canon after the last accept's witness, never over it; defect_found after convergence, no reopening; the journal is append-only.
