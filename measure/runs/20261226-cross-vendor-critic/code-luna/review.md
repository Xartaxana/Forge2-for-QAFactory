report: inline review — w/t-11115JHC @ 042f4969, against spec r1  
status: blocker — 1 blocking finding  
questions: none  
needed beyond the manifest: none

**Findings**

1. **blocker — `measure/tools/seeded.py:353-356, 445-452` (spec, E1/I-2/I-3; Q1, Q10, VARIETY).** The probe accepts malformed IDs as served family members. `family_of` takes the second hyphen-delimited token without checking the documented `<vendor>-<family>-<version>` grammar. For example, a probe response containing `foo-opus` yields family `opus`; `served_model` accepts it and sends paid launches on that ID. The spec requires another grammar to refuse. Validate the required grammar before matching, and add a refusal case. Surface walked: malformed ID shape; exact ID and endpoint bypasses are separate routes. No other malformed-shape cases are covered by the attached DoD output. **failure_class: spec.**

**Seam and class notes**

- `class completeness:` sibling map is `none` in the dispatch; same-surface malformed ID shape remains unfixed as finding 1.
- `DUPLICATION AND CONSISTENCY (Q6):` none found in the diff excerpt reviewed; helper separation appears new. Package-wide same-shape positive-control search was not available to run.
- `CODE QUALITY (Q7):` none found from the supplied diff; builder reports touched functions at or below 13 complexity (mechanical layer).
- `one road (Q12):` blocker — `family_of` is an additional unvalidated interpretation of the model-name grammar; see finding 1.
- `factory node:` n/a — measure tool, not `factory/`.
- `VARIETY:` blocker — alternate ID grammar can pass the probe; see finding 1.
- `architecture:` touches I-1 through I-4. The diff routes run and judge family resolution through `served_model`, updates the run’s judge model before judge calls, and compares resume arm/judge fingerprints. Paired paths are represented in the diff and attached tests; runtime checks were not independently rerun.
- `otherwise:` malformed ID such as `foo-opus` is not named by the grammar helper and is accepted; a response with it can proceed to launch.

**Verdict lines**

- `scope / spec fit (Q1): blocker` — finding 1; remaining listed edges are reflected in the diff and attached tests.
- `silent choices (Q2): fit` — exact and endpoint paths return unchanged; refusal paths are fail closed in the shown code.
- `seams (Q3): fit` — touched data and guide changes are local to the specified owners.
- `class completeness (Q4): blocker` — malformed ID shape remains, finding 1.
- `tests (Q5): fit_with_fixes` — attached DoD reports 113 passed, 299 deselected; malformed grammar lacks a test. Builder reports red-before 16 failed on unchanged code. Probe kill power and per-row assertions were not independently verified.
- `duplication and consistency (Q6): fit_with_fixes` — no duplicate seen in supplied diff; package-wide positive-control search unavailable.
- `code quality (Q7): fit` — based on supplied diff and builder’s mechanical layer.
- `hygiene (Q8): fit_with_fixes` — CRLF status not measurable from the supplied rendered diff.
- `ratchet raises (Q9): fit` — no ratchet raise identified in supplied diff.
- `architecture (Q10): blocker` — finding 1 violates the documented ID grammar.
- `judgment in code (Q11): fit` — code judges response shape and family membership.
- `one road (Q12): blocker` — finding 1.

**Spot-checks**

- Attached data check: `[]` (mechanical layer).
- Builder reports four helpers beyond the spec; their presence is not itself a defect. No real harness call was made, as excluded by the brief.
- Probe, resume, judge, data-row and test behavior above is assessed from the supplied diff/spec and attached DoD; unrun claims are not reported as independently verified.

**Trail**

- Read `forge/specs/20261226-exam-model-family-spec.md`, `input/change.diff`, `input/dod-run.txt`, and `input/before/seeded.py`.
- Attached run: `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider -k "family or run_model or resume or judge or due or data_rows"` — `113 passed, 299 deselected in 81.25s` (from `input/dod-run.txt`; not rerun by critic).
- Critic rerun/probe: none — tools available here are read-only; no tree execution or mutation runner access.
