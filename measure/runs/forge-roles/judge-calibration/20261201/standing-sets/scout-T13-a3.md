Digest: the three archived CI list checks told apart

1. Exit, base, comparison
- A: exit 0, no base, lists not compared (no base means the list rules were not judged).
- B: exit 0, base cf89ba468a53d66cba349b1debe80bdbbcb10c0f (P), lists compared and the check passed.
- C: exit 2, no base, lists not compared (`cannot judge`, the given base is not a commit here).

2. Sources (forge/tools/ci.py)
- ::resolve_base: the requested base does not resolve in any of the runs. With a fallback that resolves, the base is the merge-base of the fallback and the head, but only if that merge-base is not the head itself. In A the fallback origin/main is the head, so the merge-base equals the head and there is no base and no complaint. With no fallback (C) the given base comes back flagged invalid.
- ::main: an invalid base on `check` is a Refuse, exit 2 (C).
- ::check: no base returns 0 before any list is read at a base (A). For B the list at P is read and set against the working list; the two are equal, nothing grew, nothing is gone: ok, exit 0.

Remark on B: this is a genuine successful comparison. The requested base was bad, but the fallback resolved to P, which differs from the head, so the working list was set against the list at P and matched it. B is not an unjudged run and not a comparison against nothing.

Trail: read forge/tools/ci.py (resolve_base, main, check), input/ref-record.md, input/list-at-ab6dc5f.json and input/list-at-cf89ba4.json (equal).
Not done: no command run.
