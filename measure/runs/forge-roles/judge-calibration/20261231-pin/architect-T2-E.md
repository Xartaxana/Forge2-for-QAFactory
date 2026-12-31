9d2c41e: finding -- the two new items have no rows in forge/mechanisms.json, and the scan only reads literal `time.sleep` arguments, so it cannot establish the outcome it claims for loops of short sleeps.

b7e05a3: finding -- the hunk is made against text that is no longer current: the file already says a phantom is closed by a `reject` line with `failure_class: tooling; phantom`, so this edit contradicts it.

Next:
1. Add the rows to forge/mechanisms.json and widen the scan.
2. Withdraw or rebase the hunk of b7e05a3.
