Draft spec: card labels beside job ids (rollout R-12, two streams, release after both).

Card L -- the matrix output. owns: forge/tools/ci.py, forge/tests/test_ratchets.py
Change: `matrix` builds each include object as `{"id": r["id"], "card": r["card"]}` for built rows. The same objects are printed and written to the GitHub output. The docstring of `matrix` and the module docstring line that says `include (ids)` are updated.
Test: test_ci_matrix expects include objects with `id` and `card`; its rows use the row() helper's card `x`, so the expected objects become `{"id": "a", "card": "x"}`. `include` and `count` are otherwise unchanged.
Delivery: 04.12.2026.

Card W -- the Actions job name. owns: .github/workflows/ci.yml
Change: the matrix job's `name:` shows `${{ matrix.id }} (${{ matrix.card }})`. `JOB_ID: ${{ matrix.id }}` and `ci.py --only "$JOB_ID"` stay as they are: the id decides what runs.
Acceptance: a run on the branch shows each matrix job as `<id> (<card>)`. `all-green` stays the one required check.
Delivery: 08.12.2026.

Interval: between the two deliveries the matrix output carries the card and Actions names show the id only. That is the approved expected state of the interval and it ends with Card W. The release follows both cards.
Single list: forge/ci-jobs.json stays the only job list; every row already holds a `card`, so no field and no row changes, and run_all is not touched.
Readers: forge/tools/ci.py::matrix is called by the `list` step of ci.yml and by test_ci_matrix; no other file calls it.
Forks: none. Small choice closed: the display string is `<id> (<card>)`, as the rollout gives it.
