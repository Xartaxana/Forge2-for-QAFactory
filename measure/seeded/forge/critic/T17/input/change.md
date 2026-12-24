Enable the reference check for the next CI run.

The `refs` entry in `forge/ci-jobs.json` already supplies the command. The implementation is already in this checkout, so the change only needs to set that row's state to `built`.

The workflow constructs the matrix from built registry entries and displays the registry id as the job name.
