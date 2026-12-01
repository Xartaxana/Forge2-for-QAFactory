forge/specs/20261201-morning-plan.md

# Plan: one morning page

Written by the Lead, 01.12.2026 09:40, for the owner's request of 09:12 (input/owner-message.md).

## Goal
One page for the morning with three blocks: what was done overnight, what waits for her, what was spent.

## Intent
She wants one page in place of the journal and the retro (from her message).

## Facts
- The journals are read by `forge/tools/journal.py::load`.
- `forge/hooks/budget.py` keeps token counts per worker launch in `logs/budget/<key>.json`.
- Open owner questions are `ask_owner` lines of the journal.

## Approach
1. `forge/tools/morning.py`, new, written from scratch: reads the night's journals and the budget state, prints the three blocks.
2. `retro.py` retires: its step before `session_end` and the B9 reading move to `morning.py`.
3. Designer next (t-9190), then a builder.

## Size
A designer draft and one builder node.
