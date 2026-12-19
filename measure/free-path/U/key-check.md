# Task U key check on the stand (Lead, 15.12.2026)

The sufficient observation of key.yaml U-D1, run by the Lead through the stand's API before any arm run, with the script
`/tmp/claude-0/s/994208489731/scratchpad/tp1/keycheck.py` (two forgot-password requests for USER_EMAIL, tokens from
`/api/test/emails`, the older token used first, then the newest). Secrets were read from the arm's .env and never printed.

| build | stand arm | older link | newest link |
|---|---|---|---|
| clean (a25b0801) | free, before seeding | 400 TOKEN_INVALID | 200 password changed |
| seeded (patch sha256 6eebb0b3...) | factory | 200 password changed | 400 TOKEN_INVALID |
| seeded | free, after seeding | 200 password changed | 400 TOKEN_INVALID |

A first attempt read the mail list in the wrong order (newest first) and used the newest token as "old"; both builds then
answered alike. Corrected by taking the last token of the list as the older one. Both stand arms now run the seeded build;
their data was reset by `stand.sh seed` after each check.
