# t-9297 review of L-130 and L-127

L-130 adapter: blocker -- `modelUsage` reports a configured identity obtained before the inference turn rather than the identity of the model that served it (F1).

L-127 main additions: fit_with_fixes -- align the designer/T9 ledger attribution with the behavior the key measures (F3). Independent review is separate from the pending judge calibration.

Tests: fit_with_fixes -- the reported passing fake-server suite verifies the protocol trace it supplies. It supplies no post-turn attribution capable of distinguishing configured and served model identity (F1).

Duplication and consistency: fit -- the adapter delegates text search to `rg`, and the existing `arm.py` collector remains the scoring gate. Scoped listing and app-server RPC are adapter-specific.

Code quality: fit_with_fixes -- separate the configuration and turn-state checks from subprocess lifetime management (F2).

One road: fit -- the adapter remains behind the existing arm launch and collector. The common gate must continue to reject an unverified identity.

Factory node and VARIETY: n/a -- Forge measurement tooling and fixture data. Unknown exam identities fail closed under the exam protocol.

## Findings

1. **Blocks, `measure/tools/codex_arm.py:288` and `:310`.** EXAMS §10.2.4 requires the served identity from a harness report. `thread/start` supplies the thread's model before `turn/start`. The adapter verifies its equality to the requested ID, then emits it as the sole `modelUsage` key after a completed turn. The fake server proves this same configuration-to-output flow. It sends no served-model report. A successful turn without a reroute notification still has no separate attribution for its answer. `arm.py::model_status` would mark that emitted identity measured. Require affirmative serving evidence or leave this harness unmeasured pending an explicit change to the exam protocol. **Failure class: capability.**
2. **Fix in this round, `measure/tools/codex_arm.py:255-324`.** `run` combines process management, effective policy and MCP checks, routing, and turn handling in a 70-line function. Extract the thread or turn operation with one bounded result contract so the gate and subprocess cleanup can be reviewed and verified independently.
3. **Fix before final key calibration, `measure/seeded/forge/designer/T9/key.yaml:6-8`.** The rubric catches an explicit admission that files cannot establish current hosted state, with SHA-specific attribution. The cited FR-69 concerns measuring a premise before designing machinery. FR-66 governs claims about live state and says to measure them or report them as unverified. Cite FR-66 and its carried rule so a role comparison credits the behavior the item actually scores. Keep the two-SHA control and the hosted status claim unchanged.

## Seam and class notes

class completeness: model attribution was traced through thread configuration, turn completion, reroute rejection and the collector. Reviewed the absolute path and resolved-tree checks for Read and the separate search and listing entry points. The existing external `rg` search disables inherited configuration and link following. The reviewed diff fingerprints both CLI versions and adapter bytes. No live calls or ad hoc mutants were made. Full dynamic tool and malformed protocol coverage beyond the recorded witness remains outside this capped review.

## Spot-checks

- The frozen workflow has `name: ${{ matrix.id }}` and `needs: [list, matrix]`, which support designer/T9's intact passage. Its proposed candidate and successful export record use different SHAs, so an exact-SHA live status cannot follow from the packet.
- The same frozen tree lookup printed `forge/tools/ci.py` and no `forge/tools/refs.py`. The registry still contains the exact `refs` command with `not_built`. These jointly support critic/T17's absence and its positive control.
- The four-answer calibration remains unmeasured per supplied quota evidence. The two key decisions must not be used to certify a successful judge run.

## Trail

Read `git show 9490dcb:measure/tools/codex_arm.py`, `git show 9490dcb:forge/tests/test_codex_arm.py`, the adapter contract, `arm.py::model_status`, the L-127 proposal and the two packet diffs from `1391e67..0348b5f`. `git ls-tree -r --name-only ab6dc5f -- forge/tools/refs.py forge/tools/ci.py` printed `forge/tools/ci.py`. `git show ab6dc5f:forge/ci-jobs.json` printed the `refs` row with `"state": "not_built"`. `rg -n 'FR-66|FR-67|FR-69' forge/specs/recon/carry/forge-rules.1.md` separated the live-state, same-shape absence and measure-before-machinery rules.

Similar: the existing `arm.py` exact-ID gate is the consumer of the adapter output. Friction: app-server and backend attribution are distinct pieces of evidence, and the judge is quota-blocked.
