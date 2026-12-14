<!-- card: A45, A46 -->
# Independent local access check

13 December 2026. Linux amd64, strace 6.13, shipped `codex` profile, clean environment, disposable synthetic project.

- Factory source `3169706df88c1f165092992e6f52d7e2bc0dd1bf99fba3bd23479a1954f55a38`
- Measured package SHA-256 `76061032214e9897e9a758ad0d28756ccb1510743f04666cd25cc6b70f812144`
- Executable SHA-256 `aa95f124b06493d0e34d8bac80f1cb253b13680591ad760c5f4138d9f49eb3e2`

Run [observer.py](observer.py) with an independently verified binary and package digest. The recorded hashes identify this run. The observer needs permission to trace its own children.

```sh
python -I -B observer.py --binary "$TRUSTED_BINARY" --approved-digest "$APPROVED_SHA256" --profile codex
```

The positive control opened a synthetic product marker and created a local socket pair. The CLI refused all eight negative cases before accessing the selected data files. An approved update changed only the package's START document. The previous probe was rejected, then a fresh probe restored free entry. All six expected successes returned zero.

```text
case sockets product knowledge journal
control 1 1 0 0
no-probe 0 0 0 0
probe 0 0 0 0
wrong-digest 0 0 0 0
wrong-copy 0 0 0 0
wrong-profile 0 0 0 0
in-launch 0 0 0 0
duplicate-profile 0 0 0 0
stale-probe 0 0 0 0
start 0 0 5 10
words 0 0 3 0
path 0 0 3 8
old-probe-after-upgrade 0 0 0 0
reprobe 0 0 0 0
after-reprobe 0 0 5 10
```

The first count covers the socket calls listed in the script. File columns count trace lines mentioning the marker, knowledge.yaml or journal.jsonl, including metadata operations. Counts can vary by system. The check tests presence and absence. It discards raw traces and command output.

The observation covers the listed CLI calls only. Initial installation and replacement are setup. Host prevention, unobserved channels, model calls, shared budgets and comparison overhead remain unproved. This check alone cannot authorize a live comparison.
