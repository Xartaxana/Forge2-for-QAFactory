# Trial of 26.12.2026: does the exam's nested `claude -p` work in a cloud session

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Asked by the owner (W-841CWD). One cloud session on the default cloud environment, started from `main`; it changed no file, made no commit and ran no exam.
Carrier: that session's final message, read by the Architect with the cloud session reader; the numbers below are what the session printed.

| step | command | exit | result |
|---|---|---|---|
| place | `uname -srm`, `/etc/os-release`, `$SHELL` | 0 | Linux x86_64, Ubuntu 24.04, bash 5.2 |
| python | `python --version` | 0 | 3.13.18 |
| harness | `claude --version` | 0 | 2.1.358 (Claude Code); on PATH |
| git | `git --version` | 0 | 2.43.0 |
| yaml | `python -B -c "import yaml"` | 0 | 6.0.3 |
| tool | `python -B measure/tools/seeded.py --help` | 0 | prints its usage |
| login | `claude auth status` | 0 | logged in, the session's own sign-in (OAuth token, first party) |
| call 1 | `claude -p "Reply with the single word: ok" --model sonnet --output-format json` | 0 | `ok`; served by claude-sonnet-5-6; 1.7 s |
| call 2 | the same with `--model opus` | 0 | `ok`; served by claude-opus-5-6; 1.4 s |

Spent on the two calls: nearly all of it was the write of the system context into the cache (context from an empty folder).

Measured: a nested `claude -p` works there with no change to the child's environment; a family name resolves to the same ids as on the owner's computer the same day
(`main-claude-bare-20261226/results/canary-family-20261226`); Python, PyYAML, git, the harness and a sign-in are present; the flags the exam's command uses stand in `claude --help`.

Not measured (each is `estimate, not verified` until an exam step runs there): a call with the exam's own flags; a whole step under `--jobs`; limits under parallel load;
whether the sign-in survives when `arm.py` removes `GH_TOKEN`, `GITHUB_TOKEN` and `CLOUDSDK_AUTH_ACCESS_TOKEN` from the child (all three are set there);
whether an exact older id (a `5-5` one) is served there; whether the examinee's context equals the one on the owner's computer; which account's usage the nested calls draw on.
