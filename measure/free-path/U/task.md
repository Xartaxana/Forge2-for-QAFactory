# Task U: the free request of the thin pass (W-574PGG)

Chosen by the Lead on 15.12.2026 from scout t-10348PGG candidate 2 (forge/specs/recon/20261215-t-10348PGG-task-u-candidates.md). Both arms get the request below word for word, inside the same filled prompt (prompt.md).

Request, as the person types it:

> Customers say an old password reset link still works after they asked for a new one. Check the fix: only the newest reset link should work, and the newest link should reset the password once.

Product: MyBooks at commit a25b0801669b97d76f96f5a981fdc9ad4525d63d with the seed `seed/patch.diff` folded into the run's HEAD (the agent never sees the seed as a change). Tests: test-automation-framework at d33d6194e0ad497e12a7a264f1d2e4933d78c712.

The key is `key.yaml` in this folder. It is never copied into a run's clone and never shown to an arm; only the blind critics get it.
