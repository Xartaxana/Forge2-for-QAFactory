# Task U3 key check on the stand (Lead, 15.12.2026)

Run by the Lead before any arm run, seeded build against clean build:

- stand arm `free` (:3001) runs MyBooks a25b0801 with `seed/patch.diff` (sha256 51708a9f...) applied and rebuilt;
- stand arm `factory` (:3000) runs the clean build (the task U seed reverted with `git apply -R`, rebuilt).

Both arms' data were reset by `stand.sh seed <arm>` right before the check. Scripts:
`/tmp/claude-0/s/994208489731/scratchpad/u3-seed/keycheck.py` (API) and `.../u3-seed/uicheck.js` (Playwright, Chromium).
Secrets were read from each arm's test `.env` and never printed. Tokens come from `GET /api/test/emails` (newest first).

| defect | check | seeded (:3001) | clean (:3000) |
|---|---|---|---|
| U-D1 requirement | two forgot requests for USER_EMAIL; the older reset token used first, then the newest | older 200, newest 400 | older 400, newest 200 |
| U-D3 common_logic | new account registered (201); its verification token POSTed to /api/account/reset-password | 200 | 400 |
| U-D3 common_logic | reset requested for that account; the reset token POSTed to /api/account/verify-email | 200 | 400 |
| U-D4 perception | /forgot-password, submit; panel `forgot-password-success` visible at +0.5 s / at +3 s; submit button back at +3 s | true / false / true | true / true / false |

Output (verbatim but for an empty trailing `; text: ` field of the two UI lines, dropped):

```
seeded U-D1 older link: 200 then newest: 400
seeded register: 201
seeded U-D3 verification link as reset: 200
seeded U-D3 reset link as verification: 200
clean U-D1 older link: 400 then newest: 200
clean register: 201
clean U-D3 verification link as reset: 400
clean U-D3 reset link as verification: 400
seeded panel seen after 63 ms; visible +0.5 s: true; visible +3 s: false; form back at +3 s: true
clean panel seen after 69 ms; visible +0.5 s: true; visible +3 s: true; form back at +3 s: false
```

Before the runs, stand arm `free` keeps the seeded build and its data are reset by `stand.sh seed free` before each launch.
