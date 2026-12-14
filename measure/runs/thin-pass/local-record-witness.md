<!-- card: C3-1, C3-3, C3-5, C4-1, A27 -->
# One local record across processes

This synthetic basket exercise checks whether an unsupported pass can
reach report facts. Comparison mode does not imply a measured run.

## Reproduce

On Linux/amd64 (Go 1.26.12), [install and probe](../../../factory/START.md)
the trusted build on an empty approved disposable copy. Invoke the installed
`factory` in a fresh process each time. The marker does not prove isolation.
On `a1141f8`, `record init` returned usage (2) without changing files.

Run `factory record init --story demo --route story --mode comparison`.
Send this object on standard input to
`factory record add --story demo --stage sources`. First change **only**
`fields.source` to `SRC-99`; then submit the original object.

```json
{"rows":[
  {"section":"sources","fields":{"text":"synthetic blue basket"}},
  {"section":"requirements","from":["SRC-1"],"fields":{"source":"SRC-1","text":"empty basket total is zero"}},
  {"section":"understanding","fields":{"goal":"check the empty basket total"}},
  {"section":"questions","empty":"no_questions"}
]}
```

Inspect with `factory record load --story demo`. For the checkpoints
below use `factory exit_check --story demo --stage sources --when exit`.

## Installed CLI observations

- The wrong digest prevented initialization. With the approved build,
  row 2 failed without changing files. The corrected batch returned
  `SRC-1`, `REQ-1`, `UND-1`, `Q-1` at sequence 4.
- After `factory record pause --story demo --stage sources --reason "pause to inspect the basket"`,
  all seven attempts failed without changing files: add another source,
  declare empty runs for product, revise or stale `SRC-1`, pause again,
  resume product and reinitialize. `factory record resume --story demo --stage sources`
  reopened the same four rows without approving a plan.
- Run `factory docs_build facts --story demo --doc test_report`. Verify
  the returned SHA-256 against the private facts file.

Submit these objects separately via `factory record add --story demo`,
first with `--stage plan`, then `--stage tests`, without running a test.

```json
{"rows":[{"section":"checks","from":["REQ-1"],"fields":{"requirement":"REQ-1","then":["total is zero"]}}]}
```

```json
{"rows":[{"section":"results","from":["CHK-1"],"fields":{"obligation":"CHK-1.1","status":"passed"}}]}
```

Rebuild facts before and after
`factory record stale --story demo --id SRC-1 --reason "synthetic input withdrawn"`.

| Sources checkpoint | X1 debt | Exit |
|---|---|---|
| Before initialization | No record to read | 2, unknown |
| Empty record | Sources, requirements, understanding, questions | 1, refused |
| Valid batch and again after resume | None | 3, unknown |
| After staling the source | Sources, requirements | 1, refused |

X7 remained unknown on every readable record: the CLI had no trusted
list of issued knowledge. Supplying `--issued none` returned usage (2).
Every exit check and refusal preserved all file hashes.

The private facts file distinguished explicit “no open questions” from
missing tests. The unsupported pass appeared as `could not verify` for
`CHK-1.1` (`evidence not recorded`). Staling the source removed all four
rows linked by `from` from the live projection. Both snapshots had
sequence 6 but different verified SHA-256 receipts: sequence alone does
not prove freshness. No runner, independent review, approval or delivery
was established.

On a disposable copy, record/1 and guided commands refused to read or replace
each other's snapshots. Starting both formats concurrently under two spellings
of the same case-insensitive story ID produced exactly one accepted, readable
record. The losing command did not overwrite it.
