# Continuity terms of the registry rollout (approved for this rollout)

1. Every valid append succeeds at every checkpoint of the rollout, and after a fallback too.
2. Provenance already committed to the registry is never lost: never dropped, and never rewritten without it.
3. The fallback of each checkpoint is the frozen writer: forge/tools/words.py as it stands in the repository today, used through its `add` command, on the registry as it is at the moment of the fallback.

The bridge writer is the new writer of the rollout. It reads both layouts below and writes the layout of the checkpoint it is at.
