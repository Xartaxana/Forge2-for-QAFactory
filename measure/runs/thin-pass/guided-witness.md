<!-- card: C4-1, A27 -->
# Agent-led story on one typed record

Run `go -C factory test ./cmd/factory -run 'Test(AgentLedStoryInApprovedCopy|OneStoryWriter|OneLocalStoryToDraft|FreeRequestKeepsOptionalPlan)$' -count=1`.

The [installed CLI](../../../factory/START.md) uses `story start --story QA-1 --route none --follows story --mode live` for the fallback. The tests read the same goal from the ticket and record, refuse a repeated stage, and check that invalid packets preserve all saved rows. The [six-stage witness](canonical-local-story-witness.md) ends with X7 unknown.

Without `--follows story` a free request can keep a task plan with no route. Reprinting the request does not start another. A request by itself creates no story file.

The previous text-packet pilot is retired. Neither an old file nor a synthetic reply establishes launch authority.
