# Basket controls (C4-4, L-337JGZ)

The synthetic basket only runs in Go tests. From the repository root:

```sh
go -C factory test -count=1 -run '^(TestPrivateBasketReceipt|TestInstalledBasketControls)$' ./tools/run_fixture ./cmd/factory
```

The clean control charges zero for an empty basket and five for one item.
The seeded minimum charges five for both. The test checks the discrepancy,
verifies the legacy receipt in a temporary story, and compares project facts
and draft bytes before and after the receipt appears. Both must stay identical.

The installed CLI rejects the former `run_fixture` command. Neither control
runs project code or supplies evidence for a project verdict.
