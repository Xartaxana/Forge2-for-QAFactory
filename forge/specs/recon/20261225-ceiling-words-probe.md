# Probe of Q1 of the ceiling-words spec (L-643XKW): words as long as the record's bound

The Lead, 25.12.2026, on a scratch copy of main 1d5c06ff with the dashboard fix (a detached worktree, removed after the run; nothing of it is committed). One test in package `free`, run by `go test -count=1 -run TestProbeQ1 -v ./tools/free` from `factory/`: `host(t, "planbad")`, `drive(t, s, "live")` (the request stands at the planner's dead end), then `resume --choice retry --file <a file of N bytes of x>`, `status`, `next`, `resume --choice stop`, each through `say`.

| N | resume retry | status | next | stop |
|---|---|---|---|---|
| 524288 (`maxRecord/2`) | taken | prints | goes on | taken |
| 1048576 (`maxRecord`) | taken | `free: .light-factory/free/<id>/stages.jsonl is larger than 1 MiB` | the same refusal | the same refusal |

ends: the premise of item 5 holds on today's `retry` door: words of the bound's length are written, and from then on the request can be neither read, continued nor stopped by any command. Q1 is ruled (a) by the Lead, until the owner's word.
