# BUG-12: Two simultaneous sign-in merges can empty both the guest cart and the account cart (not reproduced by hand)

Requirement: openapi `/api/cart/merge` and docs/AUTH.md (the guest cart is carried over at sign-in); plain logic - merging twice must not lose items.
Severity: low - needs two sign-ins at one instant (two tabs of the same guest session) and happened 3 of 20 times; the guest items are lost.
Impact: a guest with two books who signs in from two tabs at once may find an empty account cart.
Origin: cannot be established. Build: unknown, stand: local. Cause not read to the end (`mergeGuestCart` runs in a transaction; the isolation level was not read).

Start: reset stand; guest cart with 2 books, empty account.
Steps (program only): POST /api/cart/merge twice at once as the signed-in guest. Expected: account holds 2 books. Actual: account cart empty and guest cart gone in 3 of 20 trials, both merges reported "merged 2".
Evidence: out/evidence/checks/c2.out, c3.out, c2.py. Reproduced 3 of 20 by checker 1 only. The page sends one merge per sign-in, so a person needs two tabs.
Red test: no red test: timing-dependent (3 of 20).
Links: BUG-1 (merge). Duplicates: none.
