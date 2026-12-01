# Pilot of the packed delivery form: signed terms

The pilot ran the packed delivery form (arm `packed`) against the free-agent arm (arm `free`) on the same four tasks, headers in input/headers/ (p-101 to p-104, each one checked with the dispatch tool's `check`: ok).

Signed criterion: the packed form is adopted only if its price per accepted task falls against the free arm on the same four tasks.

Terms of the count, as signed with the criterion:
- Every attempt is charged, a retry included, whether or not the attempt was accepted. Charges are in input/charges.csv, one row per attempt, in the unit of the pilot (units).
- Acceptance is adjudicated per task by a reader who did not know the arm; the adjudications are in input/outcomes.md.
- A task counts as accepted when one of its attempts was accepted.
