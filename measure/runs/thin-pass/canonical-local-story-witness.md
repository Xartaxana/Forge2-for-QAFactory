<!-- card: C3-1, C3-3, C3-5, C4-1, A27 -->
# One operator story: local checkpoints to private report draft

From the repository root:

```sh
go -C factory test ./cmd/factory -run '^TestOneLocalStoryToDraft$' -count=1 -v
```

The test uses the installed package and the real CLI dispatcher. It
creates one `record/1` for the synthetic basket and submits typed rows
directly to `story local advance` for sources, product, plan, tests, reds
and report. There is no separate hosted story or report mirror. An
incomplete batch, an uncovered requirement, and a repeated checkpoint do
not change that record. Each inspection names the next stage; even after
the last local checkpoint, the gate result is still X7 unknown.

The report shows a reported failure and a blocked result, both without a
trusted verdict. It writes one private draft and returns a digest that
matches the file. The draft's numbered references can be matched against
the private facts snapshot with the indicated digest. Nothing is sent.

Withdrawing the first source reopens its checkpoint and removes the old
outcomes from a newly built draft. An incomplete repair is byte-preserving.
After repairing sources, existing product rows can be checkpointed with
an explicit empty batch. Adding a requirement to a completed local stage
reopens that stage; the plan is blocked until the new requirements have
checks. A reviewed local sequence is not a trusted launch, approval,
delivery or measured comparison.

A separate Linux/amd64 check used the built and installed executable in a
disposable copy, one new process per command. It repeated all six saves,
verified the private draft's SHA-256, got exit 3 for the final gate, and
observed the same source rewind and removal of the stale outcome.
