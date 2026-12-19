# Task U3: the free request with three seeded defects (W-577PGG)

Made by the Lead on 15.12.2026 after the thin pass of task U gave no clear difference between the arms (measure/runs/phase4/free-path/unfamiliar/result.md). The owner asked for three defects in one seed, one per class of W-492PKP: `requirement`, `common_logic`, `perception`. The places were chosen from scout t-10355PGG (forge/specs/recon/20261215-t-scout-u3-candidates.md). Both arms get the same request as task U, word for word, inside the same filled prompt (prompt.md, unchanged from U), so U and U3 differ only in the seed.

Request, as the person types it:

> Customers say an old password reset link still works after they asked for a new one. Check the fix: only the newest reset link should work, and the newest link should reset the password once.

Product: MyBooks at commit a25b0801669b97d76f96f5a981fdc9ad4525d63d with the seed `seed/patch.diff` folded into the run's HEAD (the agent never sees the seed as a change). Tests: test-automation-framework at d33d6194e0ad497e12a7a264f1d2e4933d78c712.

The key is `key.yaml` in this folder. It is never copied into a run's clone and never shown to an arm; only the blind critics get it.
