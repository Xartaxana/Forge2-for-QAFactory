# Technical forks taken while building the TLA+ model of the parallel-writers protocol (L-677NVY)

Every row: decided by the Lead, until the owner's word. Each can be undone; the last column says how. The session is
a cloud coordinator on the Architect's model working a Lead's track (forge/CLOUD.md, Role and acceptance); nothing
here is the owner's word. Plan: `forge/specs/20261226-writers-protocol-plan.md`; measurement and spike:
`measure/runs/20261226-writers-protocol/README.md`.

| n | fork | taken | why | undo |
|---|---|---|---|---|
| F1 | which release of the TLA+ tools | tlaplus release v1.7.4 (TLC 2.19 of 08.08.2024), `tla2tools.jar` pinned by SHA-256 `936a2620...0e88` | the newest stable release; v1.8.0 is a rolling pre-release whose jar changes, so its hash cannot be pinned; the same hash was read on the cloud session's download and on the CI runner | change the three fields of the jar pin in the run list |
| F2 | where Java comes from | the Java the `ubuntu-latest` runner already has; no setup step | measured: the spike's job ran with it in 17 s; a setup step adds time and one more pinned action | add a setup step to the workflow; with no java the runner exits 2, red |
| F3 | the jar: cached or downloaded | downloaded on every run (2,274,532 bytes), hash checked before java starts | no cache to keep right; the download is inside the 6.4 s the command took | add a cache step keyed by the hash |
| F4 | the CI row's place | a row of its own, no group: one job `tlc` | its time and its red are read apart; 17 s start to end | give the row a `group` |
| F5 | controls | every property has a configuration with one protection off that TLC must break (exit 12), run in the same job | a checker that finds nothing must not read as green (the positive control of a negative claim) | drop the control rows from the run list |
| F6 | TLC in the cloud session | the model is also run in the session's container (it has Java 21) while it is written; pre-push never runs it (`"local": false`) | the owner's limit is her computer, which no step here touches; iteration by CI alone costs a push per try | none needed: no file records it |
| F7 | the spike's code | written by the coordinator itself (journal line `dispatch_skipped`, `builder:`), kept on the branch, replaced by the build | a probe that blocked the plan; small | revert the spike's two commits |
| F8 | number of roots | two (one checkout shared by two sessions, one clone) | the recorded collisions and merges are between two roots; three roots merging criss-cross have several merge bases and were treated by the landing review of 08.12.2026 | raise the constant and add the base bookkeeping |
| F9 | `forge/owner-words.yaml` | outside the model | append-only, ids by the same function as the work list's, its merge tested apart; a second store multiplies states and adds no race | add a second store variable and its add action |
| F10 | time, crash, liveness | outside the model: no wait for a busy lock, no crash in the middle of a write, no "eventually" property | a refusal writes nothing; no recorded case; liveness needs fairness and a larger model | add the actions and a property |
| F11 | a shared 3-letter tag | an assumption, named (6 % chance among 48 sessions, 25 % among 100; 48 of 48 distinct today) | a shared tag alone breaks nothing; widening the tag is a change of the id grammar, a decision of its own | model tags as a function that may collide; or open a record on the tag's width |
| F12 | owns across clones | stated as not checked by the protocol, left outside | by the rule the coordinator hands clones disjoint paths; a check across clones needs a shared carrier | open a record for a cross-clone check |
| F13 | how a trace reaches the real tools | a replayer as tool code, traces committed as data and written from the plan's scenarios; TLC's counterexample is compared once by the builder, not at every CI run | TLC's shortest counterexample can differ between runs; test lines may not exceed code lines (forge/TESTING.md, item 5), so the driving code is a tool and the tests a table | generate the traces from TLC's output in the job |
| F14 | pull requests | one pull request (317) from the session's branch; builders' branches stay local and are merged into it | the session may push one branch; the parts are one topic | split by cherry-picking the measurement commits |
| F15 | the red `suite` job on the spike's head | left until the build's push: `forge/tests/test_ratchets.py::test_ci_real_list_local_false_set` holds the set of rows with `local: false` and gains `tlc` in the build's batch | a non-blocking builder-class edit joins the batch (COORDINATOR, small-work batching); the pull request is a draft | none |
