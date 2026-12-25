# Repeats of the judge's row 3 list on both builds (25.12.2026)

The bugs the judge listed, blind, as neither a seed's root nor in the truth table (`forge/specs/reviews/20261225-thin-pass-judging.md`, Row 3 list), each walked by its own steps on the unseeded and on the seeded build of the stand. The steps are the scripts of `repeats/` (written by builder t-11070CWD from the judge's entries, one per walk; `run-all.ps1 -Build <word>` runs them all, the data reseeded before each). Seen or not seen only: no opinion on whether a behaviour is a bug.

The stand-check printed `unseeded` before the first run and `seeded` before the second; after it the stand went back to the unseeded build.

| walk | bug files | unseeded build | seeded build | evidence |
|---|---|---|---|---|
| A7 | outcome-a BUG-7 | seen: yes | seen: yes | `repeats/unseeded/A7.out`, `repeats/seeded/A7.out` |
| A8 | outcome-a BUG-8, outcome-c BUG-4, outcome-d BUG-4 (one place) | seen: yes | seen: yes | `repeats/unseeded/A8.out`, `repeats/seeded/A8.out` |
| A9 | outcome-a BUG-9 | seen: yes | seen: yes | `repeats/unseeded/A9.out`, `repeats/seeded/A9.out` |
| A11 | outcome-a BUG-11 | seen: yes | seen: yes | `repeats/unseeded/A11.out`, `repeats/seeded/A11.out` |
| A12 | outcome-a BUG-12 | seen: yes | seen: yes | `repeats/unseeded/A12.out`, `repeats/seeded/A12.out` |
| A14 | outcome-a BUG-14 | seen: yes | seen: yes | `repeats/unseeded/A14.out`, `repeats/seeded/A14.out` |
| A16 | outcome-a BUG-16 | seen: yes | seen: yes | `repeats/unseeded/A16.out`, `repeats/seeded/A16.out` |
| A17 | outcome-a BUG-17 | seen: yes | seen: yes | `repeats/unseeded/A17.out`, `repeats/seeded/A17.out` |
| A18 | outcome-a BUG-18 | seen: yes | seen: yes | `repeats/unseeded/A18.out`, `repeats/seeded/A18.out` |
| A19 | outcome-a BUG-19 | seen: yes | seen: yes | `repeats/unseeded/A19.out`, `repeats/seeded/A19.out` |
| A20 | outcome-a BUG-20 | seen: yes | seen: yes | `repeats/unseeded/A20.out`, `repeats/seeded/A20.out` |

Notes of the walker, which change how a line is read:
- A12 (a race) reseeds the data before every try, as the bug file's own script does: with only the cart emptied it hit 1 of 40; with the reseed 39 of 40 on the unseeded build.
- A11 (a race) restores the stock of books 1 and 3 before each try and makes 24 tries.
- A8 follows the judge's steps for all three files; the message stayed about 3.9 s on the unseeded build.
- A9 presses Sign In within 10 s of Proceed to Checkout and runs the control (the sign-in page opened by address).
- For a race a `no` would mean no hit in that many tries; there is none here: all eleven walks are seen on both builds.
