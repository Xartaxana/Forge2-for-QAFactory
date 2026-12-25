# forge/CLOUD.md -- a coordinator's start on a cloud host

Read by the Lead or the Architect of a cloud session after `forge/BOOT.md`, when the start print shows the `cloud host` line. Every line is a road a cloud session of 24.12.2026 found by trial (retros 8de61ba2, 810d6a4b, 0d704ee3, bbaf1360, a97e646a); measured again on 25.12.2026 in session 26fa1600. Rules stay in `forge/COORDINATOR.md` and `CLAUDE.md`; this page holds only what differs on the cloud host.

## First command
- Run `bash forge/tools/cloud_start.sh` before anything else. It prints what it did, one line per step.
- The clone is shallow and pre-push refuses a shallow clone: the script fetches the history (`git fetch --unshallow origin`; measured: 620 commits before, 3295 after).
- The local gates need Python 3.12 with `forge/ci-requirements.txt`: the container's `python` is 3.13 with no pytest and no pyflakes, pip refuses a system install, and on 3.13 the `suppress`, `vulture` and `crap` rows print `not judged here`. The script builds the environment (default `$HOME/.forge-venv312`) and prints the prefix `PATH=<environment>/bin:$PATH`.
- Put that prefix before every python command, and into every worker's dispatch: a shell call keeps no state, and an export written to the profile does not reach the next call (measured).
- The fetch moves `origin/main`: merge `origin/main` into the branch before the first push, and again whenever pre-push prints a base finding of the `worklist` row (its `door:` line says so).

## What the host lacks
- `forge/tools/memory.py find` is refused (no memory archive beside the checkout): the `Память:` line of a designer brief says `not searched: cloud host`.
- The Architect session on the owner's computer cannot be messaged: everything it must know stands in the pull request text. The owner's machine paths named in notes and rules (`C:/QAFactory/...`) do not exist here.
- Three of five retros of 24.12.2026 stood only on their session branches: read another session's files by `git fetch origin <branch>` and `git show FETCH_HEAD:<path>`.

## Work list and pull requests
- GitHub cannot merge `forge/worklist.yaml` or `forge/owner-words.yaml` (their merge driver is local, `.gitattributes`): every pull request that touches a store reads behind or conflicting as soon as main's store moves. So the store changes of a track ride in ONE pull request, the other pull requests of the track do not touch the stores, and `origin/main` is merged into that one branch locally right before landing is asked.
- The short road to that one pull request: the session's own branch is the main checkout, the only tree where `worklist.py` and `words.py` write (they refuse a linked worktree). Close the track's records there (`worklist.py set L-<n> --state done --commit <sha of the work>`), commit the stores whole with the journal, and open the records pull request from the session branch; it lands last. Closing a record on another work branch needs a clean clone of that branch (clone, `set`, commit, fetch back): avoid it.
- Builders' branches `w/<task>` are cut from `origin/main`, not from the session branch, so a work pull request carries no journal and no store.
- Open a pull request as a draft early, so CI runs on every push; mark it ready when its text is complete: What, Checks (commands and their tails), Not proven, Decided by the Lead.
- Landing belongs to the Architect session on the owner's computer: a cloud coordinator never merges a pull request and never pushes `main`.
