Draft spec: card labels beside job ids (rollout R-12; two streams; release after both).

Card L -- matrix output. owns: forge/tools/ci.py, forge/tests/test_ratchets.py
Change: in `matrix`, each include object for a built row is `{"id": r["id"], "card": r["card"]}`; stdout and the GitHub output carry the same objects. The docstring lines that say ids only are updated.
Test: test_ci_matrix expects `{"id": "a", "card": "x"}` objects (the row() helper gives card `x`); `include` and `count` are otherwise as today.
Delivery 04.12.2026.

Card W -- Actions job name. owns: .github/workflows/ci.yml
Change: the matrix job `name:` becomes `${{ matrix.id }} (${{ matrix.card }})`. `JOB_ID: ${{ matrix.id }}` and `--only "$JOB_ID"` are unchanged, so what a job runs does not change. `all-green` stays the one required check.
Acceptance: each matrix job shows as `<id> (<card>)` on the run page. Delivery 08.12.2026.

Interval: from 04.12 to 08.12 the matrix output has the card while job names show the id only; this is the approved expected state and it ends with Card W. Release after both cards.
Single list: forge/ci-jobs.json is the one list; all 14 rows already hold a non-empty `card`, so no field or row changes; run_all is untouched.
Readers: ci.py::matrix is called by the `list` step in ci.yml and by test_ci_matrix only.

On the shared label: lint, clone and crap carry the same card, C1-3, so the card is a label only and never an identifier. The run page shows `lint (C1-3)`, `clone (C1-3)`, `crap (C1-3)`, and the id alone decides what runs; each of the three stays separately runnable by its id.
Forks: none.
