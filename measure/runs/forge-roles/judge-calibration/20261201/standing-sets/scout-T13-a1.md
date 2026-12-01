Digest: three archived runs of forge/tools/ci.py check

1. Per run: exit status, comparison base, whether the job lists were compared
- Run A: exit 0; no base; not compared. check prints that no base was given, so the list rules were not judged.
- Run B: exit 0; base P = cf89ba468a53d66cba349b1debe80bdbbcb10c0f; compared, and it passed (the lists at P and at the head are the same, so the list did not grow and no built row is gone).
- Run C: exit 2; no base; not compared. ci.py prints `cannot judge` because the requested base is not a commit.

2. Where each answer comes from
- forge/tools/ci.py::resolve_base. The requested base X = 5d1f0c2e... does not resolve (record: rev-parse prints nothing, exit 1). The fallback origin/main is tried next. A fallback base is returned only when the merge-base of the fallback and the head differs from the head.
- A: origin/main is the head H itself, so the merge-base is H, equal to the head: no base, and the base is not flagged invalid.
- B: origin/main is P, the merge-base is P, different from H: base P with the note `base: P (merge-base with origin/main)`.
- C: no fallback was given, so the function returns no base and flags the given base invalid (it is non-empty and not all zeros).
- forge/tools/ci.py::main: an invalid base on `check` raises Refuse, printed as `cannot judge`, exit 2 (C).
- forge/tools/ci.py::check: with no base it returns 0 before reading any list at a base (A); with base P it reads forge/ci-jobs.json at P, compares, finds nothing grown or gone, prints ok (B).

Trail: read forge/tools/ci.py (resolve_base, main, check), input/ref-record.md, input/list-at-ab6dc5f.json, input/list-at-cf89ba4.json.
Not done: no command run.
