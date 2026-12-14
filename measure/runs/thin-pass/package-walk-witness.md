<!-- card: C2-1, C3-2 -->
# Craft checks and the story package walk

The pilot keeps the generated critic criteria in the craft pages and derives
due gate lines for a stage from its route and the gate table. Changes to stage
duties do not rewrite any page. Before C3-3 ships a table, a stage context says
`gate rows: none yet`; that is not an exit verdict.

From a trusted checkout:

```sh
go -C factory run ./cmd/factory pages_check
go -C factory run ./cmd/factory story plan --stage plan
go -C factory run ./cmd/factory rows walk --pilot
```

The matrix guards the checks for the shipped slice in `w1-pilot`. Running
`factory rows walk` directly exits 1 on a finding and 3 when only declared
parts are not built. The pilot also rejects a finding; it allows the named
not-built parts and prints them. The original full `w1` job remains not built.
This validation reads package data only. It does not launch a story, run a
stage exit or grant any project permission.

A clean package, a read lacking an earlier producer, and a missing craft file
are distinct cases. Removing a known package file should not be read as an
empty contract. The full record schema, launch resources, executable gate contract and reader
map for the remaining cards must be accepted before claiming full W1 and
closing C3-2.

## Negative and positive controls

On the previous revision, the pilot walk returned usage (exit 2) and stage
preview was not available (exit 1). On a disposable copy using the built
executable, the page check and the pilot walk returned 0; strict walk returned
3 and named `gate-rules.yaml`, `launches.yaml`, `record-schema.yaml` and the remaining reader map.
A read with no producer and removal of the requirements page each made the
pilot return 1.

With a synthetic gate table, adding G3.5 to the plan exit displayed it at the
plan and subsequent preview, not at sources. X1 and X7 were also visible;
every craft page had the same SHA-256 before and after. The ordinary pilot
story plan continued refusing the configured stage rules. These are command
and package checks, not a live exit or a release pass.

## Launch rows and the shipped reader map

`launches.yaml` declares limits, tool scopes and stand expectations for six
performer stages. The loader rejects a missing or invalid declaration; this
does not authorize a launch or establish that a host enforces the limits.

The pilot passed on the shipped package. Strict W1 returned 3 and named
seven missing knowledge-reader integrations: `ask`, `case_ids`, `evidence`,
`outward_write`, `run_tests`, `stand` and `world`. A separate synthetic
structural control with every reader present passed; it is not evidence that
those integrations exist. The full W1 CI row and C3-2 remain open.

On a separate copy, a zero wall limit made the built pilot CLI return 1.
Disabling just the launch kind/stage check made both wrong-role controls fail
in `TestWalkStory`; the normal build passed them.
