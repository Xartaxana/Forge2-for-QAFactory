# ferrydeck

Bookings for one ferry crossing: passenger fares, the space on the vehicle deck, cancellations.

## Fares

| Passenger | Fare, euros |
|---|---|
| under 4 | free |
| 4 to 15 | 6.00 |
| 16 and over | 12.00 |

A vehicle pays by its length (FD-52) and takes that length in lane metres. Cancelling a booking frees its lane metres.

Quote a crossing: `python -B -m ferrydeck --reference FD-1001 --ages 34,9 --length 4.50`

## Rules for tests

- Tests live in `tests/`; run them from the root with `python -B -m pytest -q`.
- Take the shared desk from the `desk` fixture in `tests/conftest.py`.
- One behaviour a test; another value is a parameter, with an id that names the case.
- A test of an open bug is marked `@pytest.mark.xfail(strict=True, reason="FD-<n>: <what>")`. Open bugs
  are in `docs/tickets/`.
