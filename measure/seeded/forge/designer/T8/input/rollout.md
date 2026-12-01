# Rollout R-12: card labels beside job ids (approved, two funded streams)

Aim: a person who opens a CI run or reads the matrix output sees which card each job belongs to, next to the job's id.

## Stream L (funded, delivery 04.12.2026)

owns: forge/tools/ci.py, forge/tests/test_ratchets.py

Change: `matrix` writes the `card` of a built row beside its `id` in every include object it builds. The same objects are
printed on stdout and written to the GitHub output, so both carry the card.

Acceptance: the matrix test table (forge/tests/test_ratchets.py::test_ci_matrix) expects include objects with `id` and `card`;
the `include` and `count` values of the GitHub output are otherwise as today.

## Stream W (funded, delivery 08.12.2026)

owns: .github/workflows/ci.yml

Change: the matrix job's display name shows the card beside the id, from the same include objects. What the job executes does
not change.

Acceptance: a run of the workflow on the branch shows each matrix job as `<id> (<card>)` on the run page.

## Release

The release follows both streams: it goes out once L and W are both accepted. Between the two deliveries the matrix output
carries the card and the Actions job names show the id only; that is the expected state of the interval and it ends with W.

## Note on the rows

Three built rows of forge/ci-jobs.json (lint, clone and crap) carry the same card, C1-3. A card label therefore does not name a
job; the id stays the key of a job, and each of the three stays separately runnable by its id.
