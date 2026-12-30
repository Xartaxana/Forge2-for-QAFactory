# Live check of the reviewed gateway and `run --jobs`, SubQ Savant 1.5, 22.12.2026 (L-133)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Not an exam result: nothing here enters the table of `../result.md`.

- `designer/`: set `designer`, bare, `--repeat 2 --jobs 4`, code 461e9314 (gateway log `gateway.jsonl`). 260 of 260 calls 200, none retried; on all 224 conversation calls the reasoning of every earlier tool turn went back. 17 bare runs measured, 15 judge runs measured, 2 not.
- The 2 unmeasured judge runs are designer/T7: the judge prompt goes on the command line and Windows refuses one over about 32 KB (the known limit in arm.py::fill). The runner marked them unmeasured and ran T7 a third time, whose answer was too long again. The exam itself has no such row (0 in `../../all/20261222/runs.jsonl`).
- `canary-final.log`, `gateway-final.jsonl`: canary, `--repeat 2 --jobs 2`, final gateway (sha256 29ce9b8a). 14 of 14 calls 200, `modelUsage` equals the log without side calls in 2 of 2 runs; rows in `../../canary/20261222-2`.
- Not met live: a retry, a cut stream, an error inside a stream, a client that leaves; those are proved by tests only.
