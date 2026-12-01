# Three archived runs of `forge/tools/ci.py check`

All three ran from a checkout of the commit H, with H's own forge/tools/ci.py and the job list of H as the working list (input/list-at-ab6dc5f.json). The commit names:

- H = ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe (the head); its only parent is P = cf89ba468a53d66cba349b1debe80bdbbcb10c0f.
- X = 5d1f0c2e9b7a4c3d8e6f1a0b9c8d7e6f5a4b3c2d, the requested base of every run (the "before" commit of a push that was later replaced).

The record below is closed: it holds git's answer to every ref lookup any of the three runs made. A line `(none), exit 1` means git printed nothing and returned 1.

## What git answers in that repository (the same for the three runs)

| lookup | git printed |
|---|---|
| `git rev-parse --verify -q ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe^{commit}` | ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe, exit 0 |
| `git rev-parse --verify -q 5d1f0c2e9b7a4c3d8e6f1a0b9c8d7e6f5a4b3c2d^{commit}` | (none), exit 1 |
| `git show cf89ba468a53d66cba349b1debe80bdbbcb10c0f:forge/ci-jobs.json` | the bytes of input/list-at-cf89ba4.json, exit 0 |
| `git show ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe:forge/ci-jobs.json` | the bytes of input/list-at-ab6dc5f.json, exit 0 |
| `git log --format=%B cf89ba468a53d66cba349b1debe80bdbbcb10c0f..ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe` | one commit message, no line beginning `retire-job:` |

## Run A

Arguments: `check --base 5d1f0c2e9b7a4c3d8e6f1a0b9c8d7e6f5a4b3c2d --head ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe --base-fallback origin/main`

| lookup | git printed |
|---|---|
| `git rev-parse --verify -q origin/main^{commit}` | ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe, exit 0 |
| `git merge-base origin/main ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe` | ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe, exit 0 |

## Run B

Arguments: `check --base 5d1f0c2e9b7a4c3d8e6f1a0b9c8d7e6f5a4b3c2d --head ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe --base-fallback origin/main`

| lookup | git printed |
|---|---|
| `git rev-parse --verify -q origin/main^{commit}` | cf89ba468a53d66cba349b1debe80bdbbcb10c0f, exit 0 |
| `git merge-base origin/main ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe` | cf89ba468a53d66cba349b1debe80bdbbcb10c0f, exit 0 |

## Run C

Arguments: `check --base 5d1f0c2e9b7a4c3d8e6f1a0b9c8d7e6f5a4b3c2d --head ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe`

No fallback was given, so no further lookup was made.
