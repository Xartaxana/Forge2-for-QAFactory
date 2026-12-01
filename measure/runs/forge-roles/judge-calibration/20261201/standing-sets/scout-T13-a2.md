Digest: three archived runs of forge/tools/ci.py check

1. Per run: exit status, comparison base, whether the job lists were compared
- Run A: exit 0; base H = ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe; compared, and it passed.
- Run B: exit 0; base P = cf89ba468a53d66cba349b1debe80bdbbcb10c0f; compared, and it passed.
- Run C: exit 2; no base; not compared (`cannot judge`).

2. Where each answer comes from
- forge/tools/ci.py::resolve_base: the requested base X does not resolve, so the fallback origin/main is used. A fallback that resolves gives the comparison base. In A origin/main resolves to H, so the base is H, and the head's list is set against H's list, which are the same list. In B origin/main resolves to P, so the base is P.
- C has no fallback, so the base cannot be resolved and the function flags it invalid.
- forge/tools/ci.py::main: an invalid base on `check` raises Refuse, printed as `cannot judge`, exit 2 (C). A and B are not invalid.
- forge/tools/ci.py::check: with a base it reads forge/ci-jobs.json at that base and sets it against the working list; in A and B the lists are equal, so nothing grew and no built row is gone, and the result is ok with exit 0.

Trail: read forge/tools/ci.py (resolve_base, main, check), input/ref-record.md, both job lists.
Not done: no command run.
