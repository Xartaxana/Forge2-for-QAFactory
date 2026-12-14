<!-- card: C4-1, A27 -->
# Synthetic story handoff

Run `go -C factory test ./tools/run_stage -run '^TestStandardStoryDispatch$' -count=1 -v`.
Six disposable test processes consume scoped stage inputs. A wrong stage or a failed process stops the simulation. The test uses an in-memory replay and creates no second story format.

`go -C factory test ./cmd/factory -run '^TestOneStoryWriter$' -count=1` checks that the installed CLI refuses an unverified launch. Neither exercise verifies a live host, isolation, restart of a hosted attempt, budget, approvals or delivery.
