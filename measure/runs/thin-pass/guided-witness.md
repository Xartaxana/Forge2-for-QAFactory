<!-- card: C4-1, A27 -->
# Guided story: installed CLI witness

The local mover runs on a disposable, approved synthetic copy. The input is [story-replay.json](story-replay.json). It is adapted into one packet per stage, carrying the knowledge ID issued by the guided story. This is a witness for the lifecycle and data handoff, not a harness run or the A27 comparison.

The installed executable was invoked as a new process for each start, resume and advance. Resume showed sources, product, plan, tests, reds and report in order. The scoped input counts were 0, 4, 6, 6, 9 and 17. Dropping the pinned knowledge ID and repeating an accepted stage were refused, leaving the saved bytes unchanged. The final report was read back from another process; its SHA-256 was `61f78b2575d24723acd48b75a4e757e8f93dce5b1bffa8242b746d0b3ae07b9b`. Nothing was delivered externally. No free-request journal was created. Standard story start refused with `no_move: host_launch`.

The same lifecycle and its controls run without a host:

```sh
go -C factory test -run TestGuidedStoryInApprovedCopy ./cmd/factory
go -C factory test -race ./tools/run_stage ./tools/local ./tools/knowledge ./cmd/factory
```

Not verified: hosted agent launch or isolation, actual product findings, the full C3-1 schema, gates beyond this guided slice, cost or speed. The three-arm measurement is later work and this witness does not make any slot scoreable.
