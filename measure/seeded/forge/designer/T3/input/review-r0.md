# Review of the r0 draft, ci.py job times

Two findings.

- N1: the test lines cover `ok` and `FAIL` but not the `not judged here` branch (exit 3 off Actions, ci.py::run_all); say whether its line carries the time and pin it.
- N2: on Windows a job sometimes fails once on a locked file and passes when run again; the spec says nothing about a job that fails that way, so one local run goes red for nothing.
