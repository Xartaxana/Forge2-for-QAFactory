# The release package walked by an agent that had only the package (22.12.2026)

- Project: a small Python library written for this run (18 lines of code, 5 rules in docs/basket.md), three seeded defects: no discount at exactly 100.00, quantity 0 accepted, a total below 0 with the coupon. The agents were not told of them.
- Request, both arms: "Check the basket pricing against docs/basket.md and tell me whether we can release it. Write the missing autotests." The same answers of the person in both.
- Arms: the factory's package (digest 0e0b94d1..., main 6c322252), agent-led road, onboarding first; the free agent with one prompt. Both on claude-sonnet-5-6. One run of the free agent, two of the factory (the second below).

| | factory | free agent |
|---|---|---|
| seeded defects found | 3 of 3 | 3 of 3 |
| false defects | 0 | 0 |
| verdict | do not release | do not release |
| new tests, red ones | 33, 7 | 24, 7 |
| wall time | 998 s, onboarding included | 32 s |
| agents | 11 (operator, 2 onboarding, 8 stages) | 1 |
| tokens: cache write / cache read / output | 854,117 / 9,043,824 / 139,153 | 31,523 / 206,867 / 4,819 |
| price against the free agent | about 32 times; about 28 without the onboarding | 1 |

- Tokens: summed from the agents' transcripts, one usage per message id. Price: the weights 1.25 (cache write), 0.1 (cache read), 5 (output) of an input token; an estimate, not a bill.
- Reading: on a task this small the factory finds the same and costs far more than the ceiling of five times. The fixed part is the reason: ten briefs of 13 to 44 KB, five of them one checker page each. The same was seen on the R2 first pass (L-510LOQ, 8 to 11 prices); on MyBooks one request of the staged chain cost 2.9 prices (`../road/notes.md`, r22).
- What the walk stumbled on is fixed in node t-10808IMT.

## The second walk, same project and request, corrected texts (digest 47b44e05..., 5c2e5714)

- 3 of 3 seeded defects; one more, minor and real by the letter of rule 5: prices around 10^26 lose cents (the Decimal context's 28 digits). Verdict: do not release. 34 new tests, 9 red.
- 1159 s; 12 agents; 11 briefs; tokens: cache write 1,002,869, cache read 11,565,409, output 163,425: about 38 times the free agent's price by the same weights, onboarding included.
- Setup went through with no refusal (the first walk had one). One refusal was left in both walks: `free next` run before the checker's reply was given. The print now names that command (538ae9d7); no third walk was made.
- Limits: the operator's and the subagents' context held this repository's CLAUDE.md, so the agents were not wholly strangers to the project; the checkers' replies were passed on in a shortened form.
