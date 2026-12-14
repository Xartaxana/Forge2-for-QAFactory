<!-- card: C0-2, C0-4 -->
# MyBooks on a disposable Linux host

From a clean operator terminal, use a physical path outside all three source trees. Supply a new directory or the private directory of this same stand. Prerequisites are Linux, Bash, Node 22 or later, npm, Git, OpenSSL, tar, flock, Docker Compose v2 and access to the local Docker socket. The first run needs GitHub, package and image downloads. Only use synthetic data.

```sh
bash measure/mybooks/stand/stand.sh up /workspace/mybooks-stand
bash measure/mybooks/stand/stand.sh check /workspace/mybooks-stand
bash measure/mybooks/stand/stand.sh stop /workspace/mybooks-stand
```

- **up** fetches the two pinned source revisions if missing, checks the commits, starts two Docker projects and builds the application once. The second arm gets its own files from that build. On initial creation the script applies migrations and seeds each database. On reuse it starts existing services and checks the pair without reseeding. It refuses to initialize a missing application against existing database credentials unless it recorded an unfinished setup before creating those credentials.
- **check** uses each test copy's Playwright request client to read the local catalog and mail count. It requires live applications with connected databases, matching build IDs and matching catalog fingerprints across 38 books. It does not open a browser, follow redirects or fetch cover images.
- **stop** stops just this pair, leaving the private runtime and named database volumes in place. Treat mail as transient. Keep this directory private. Never publish its files, logs, synthetic secrets or authenticated browser state.

| Arm | Application | PostgreSQL | SMTP | Mailpit |
|---|---|---|---|---|
| factory | 127.0.0.1:3000 | 5433 | 1025 | 8025 |
| free | 127.0.0.1:3001 | 5434 | 1026 | 8026 |

One pair per host. The scripts use the Compose projects `mybooks-factory` and `mybooks-free`. Run from the same directory on the same host if the files and volumes survive. On a replacement machine, start from an empty directory and rerun `up`. Never transplant a lone password file or reuse a previous experiment's working tree as a clean control.

## Interrupted setup

Both `up` and `check` reject tracked changes and non-ignored untracked files in either source checkout and both test copies. Preserve any changes outside the stand and restore clean checkouts before retrying.

Inspect the affected arm under `runtime/<arm>/` on the same host.

- With `setup.pending` or `npm.pending`, rerun `up`. It saves incomplete files in private `partial.*` directories and retries the failed installation. A failed fetch leaves its own private `*.fetch.*` directory.
- Older stands may lack `npm.confirmed`. In that case `check` refuses readiness and the next `up` saves the existing test dependencies under `partial.*` and runs `npm ci` once. The existing database keeps its data.
- With `seed.pending`, both commands stop. An operator must independently verify that this arm's synthetic seed completed successfully before renaming `seed.pending` to `seed.confirmed` and rerunning `up`. If uncertain, preserve the runtime and start a fresh pair on a new host.

Run `bash measure/mybooks/stand/test-stand.sh` to exercise failures and restarts using disposable Git fixtures and doubles for services, Node and npm. The test runs offline and does not check the live application.

## Before another measurement

A restart preserves state. A comparison requires fresh copies, a reset of each arm's synthetic data and inbox, a new input fingerprint and the safety evidence in the [free-first plan](../../../forge/specs/20261213-free-first.md). Preserve earlier results outside the runtime. Use a new disposable host for a completely fresh pair. For a deliberate database-only reset on a stopped application with its database running, the operator can use `node measure/mybooks/stand/app.mjs seed <stand-root> <arm>`. This replaces the arm's test records. It does not reset files or mail. Never give these operator commands or the private environment to an agent under test.

## Verification on 13 December 2026

The application source was [MyBooks](https://github.com/e-semenyuk/MyBooks/commit/a25b0801669b97d76f96f5a981fdc9ad4525d63d) and the test source was [MyBooks-TAF](https://github.com/e-semenyuk/MyBooks-TAF/commit/d33d6194e0ad497e12a7a264f1d2e4933d78c712). Node v24.22.3 and npm 11.19.1 were used. Initial setup was exercised in individual steps. The combined commands were tested on the prepared pair including a full stop, start and check. Both arms retained build ID `YEAkowqXy9_S2VNII5YDZ`, 38 catalog entries and zero messages. The SHA-256 of the sorted catalog fields in check.mjs was `91fcf919b9c8c2581747eb6126dfe9d9b3ce9673a3104514946b5e4338c674b8` before and after restart. New builds can have different IDs. This is a readiness check for the stand only.
