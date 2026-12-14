<!-- card: C3-1, C3-3, C3-5, C4-1, C4-3, C4-8, A27 -->
# Empty basket: offline story through private report facts

From the repository root:

```sh
go -C factory test ./cmd/factory -run '^TestStandardStoryDispatch$/^basket$' -count=1 -v
```

On one disposable project, the shipped CLI refuses to launch without a
verified host. The test injects the [test-only host](standard-launch-witness.md)
and starts six fresh processes for `QA-1`: sources, product, plan, tests,
reds and report. Each consumes the previous stages' scoped inputs. An item
costs five. The seeded calculation charges five for an empty basket instead
of zero; one item still costs five. The two-item case is unavailable.
Resume returns the same hashed, undelivered report without a seventh launch.

The standard pilot does **not** write `record/1`. After each accepted stage
the test, acting as a local operator, submits the same performer drafts to
a separate `QA-BASKET` record. It transfers neither proof nor delivery.
The operator asks and answers a local question, resumes, checks private
understanding and plan facts and previews one case annotation. Publication
stays unknown. Each stage has zero local debts, but exit code 3: X7 is
unknown without a trusted list of issued knowledge.

The test verifies the three facts-file receipts. The final facts trace
`REQ-1` to both obligations: `CHK-1.1` links to `TST-1` and the reported
failure `RES-1`, without trusted evidence; `CHK-1.2` has no linked test
and a blocked `RES-2`. Both remain unverified. This exercise proves the
local handoffs, not a live run, independent acceptance, cost or delivery.
