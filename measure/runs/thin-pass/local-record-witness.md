<!-- card: C3-1, C3-3, C3-5, C4-1, A27 -->
# One local record across processes

Run `go -C factory test ./cmd/factory -run 'Test(OneStoryWriter|AgentLedStoryInApprovedCopy|RecordCLIPauseResume|RecordCLIRefusesMalformedInput|OneLocalStoryToDraft)$' -count=1`.

The [current entry](../../../factory/START.md) creates one record/1 per ticket. The [story witness](canonical-local-story-witness.md) checks readback, rollback on an invalid batch and reopening an earlier checkpoint. The low-level edit tests use a seeded snapshot. There is no separate CLI initializer or migration.
