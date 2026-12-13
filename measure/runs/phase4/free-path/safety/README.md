<!-- card: A46 -->
# Free request safety checks on synthetic copies

13 December 2026. **Partial, reduced coverage.** The offline CLI checks passed on Linux amd64 with Go 1.26.12. This evidence does not establish host isolation or readiness to run cr-1.

- Factory source fingerprint `3169706df88c1f165092992e6f52d7e2bc0dd1bf99fba3bd23479a1954f55a38`.
- Local six-target package SHA-256 `76061032214e9897e9a758ad0d28756ccb1510743f04666cd25cc6b70f812144`. This identifies the measured build only.
- [Runner](smoke.py), [sanitized transcript](observations.txt) and [independent system call observation](observer.md). On an independently verified build, use `python -B smoke.py --binary <absolute-path-to-linux-amd64-factory> --approved-digest <digest>`. The runner creates temporary projects and retains them for inspection. No model or live service is launched.

Each project received nine cases. The policy API had adjacent tests, including a failing control. The simulated claims UI had a separate test directory and no runner. Both local receiver snapshots detected an allowed change and returned to their starting state after reset. All 18 cases passed on the measured build. The protected product and test files, files outside the work directory, host entry and release stayed unchanged. Each project recorded eight concurrent requests with distinct tickets, request and session IDs. Reprinting and refused launches left the journal unchanged.

During development, a substituted receipt exposed a synthetic secret through probe_state. A substituted profile also exposed it through list and register --print. Both fixtures failed on both projects. The corrected CLI builds a fresh status from fixed fields and only reads shipped profiles. Both negative controls passed on both projects. A separate local check on the API copy linked one collected path to its named request using the trusted session profile.

## Remaining evidence

The local snapshots only observe persistent file changes. They cannot detect reads, transient effects or external sends. The marker cannot authenticate a host or a person. Live allowed and denied controls, delivery reconciliation, budget enforcement, the remaining witness cases and three matched overhead pairs are open. Cost, time overhead, questions and model quality are unmeasured. No story or agent-led path was exercised.
