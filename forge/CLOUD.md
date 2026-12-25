# forge/CLOUD.md -- a coordinator's start on a cloud host

Read by the Lead or the Architect of a cloud session after `forge/BOOT.md`, when the start print shows the `cloud host` line. The roads were found by trial by the cloud sessions of 24.12.2026 (retros 8de61ba2, 810d6a4b, 0d704ee3, bbaf1360, a97e646a); `measured` marks what was measured again on 25.12.2026. Rules stay in `forge/COORDINATOR.md` and `CLAUDE.md`; this page holds only what differs on the cloud host.

## First command
- Run `bash forge/tools/cloud_start.sh` before anything else. It prints what it did, one line per step. Exit 1: the line that says `failed`, `unknown`, `not made`, `still fails` or `no python3.12` names the step; repair it and run again, a repeat is safe.
- The clone is shallow and pre-push refuses a shallow clone: the script fetches the history (`git fetch --unshallow origin`).
- The local gates need Python 3.12 with `forge/ci-requirements.txt`. The container's `python` is 3.13 without pyflakes: `lint` fails there, so pre-push refuses, and `suppress`, `universality` and `crap` print `not judged here`; python3.12's own pip refuses a system install (measured). The script builds the environment (default `$HOME/.forge-venv312`) and prints the prefix `PATH=<environment>/bin:$PATH`. `crap` was not judged locally with it either: read CI.
- Put that prefix before every python, `git commit` and `git push` command (the git hooks run the `python` first on PATH), and into every worker's dispatch: a shell call keeps no state, and an export written to the profile does not reach the next call (measured).
- Before the first push run `git fetch origin +refs/heads/main:refs/remotes/origin/main` and `git merge origin/main`; do it again whenever the `worklist` row is red with `history lost an entry of the base's` or `id present at the base is gone`.

## Role and acceptance
- The session reads its role from its actual model, never from its task (COORDINATOR, Tiers and roles): on the Architect's model it is the Architect, on a Lead's track too. It accepts its workers' returns itself, `journal.py --event accept --by architect`, with critic input where COORDINATOR, Acceptance owes it, and never its own drafts without critic input. If the host's permission check refuses the call, do not work around it: the tasks stay pending and the pull request's text names them. (case: retro e4563ded, on branch `claude/tender-brown-izhd57`: the call was refused and five tasks stayed RESULT PENDING)

## What the host lacks
- `forge/tools/memory.py find` is refused (no memory archive beside the checkout): the `Память:` line of a designer brief says `not searched: cloud host`.
- The Architect session on the owner's computer cannot be messaged: what it needs to land a pull request stands in that pull request's text, and a Lead's question to it is a work-list record `--for architect` (COORDINATOR). The owner's machine paths named in notes and rules (`C:/QAFactory/...`) do not exist here.
- Three of five retros of 24.12.2026 stood only on their session branches: `git ls-remote --heads origin` lists the branches, then `git fetch origin <branch>` and `git show origin/<branch>:<path>`.

## Work list and pull requests
- GitHub cannot merge `forge/worklist.yaml` or `forge/owner-words.yaml` (their merge driver is local, `.gitattributes`): a pull request that touches a store can turn conflicting as soon as main's store moves. Merge `origin/main` into its branch locally, once more right before landing is asked.
- A work-list change travels in its work's pull request (COORDINATOR, Small merges). The short road: merge the accepted `w/<task>` branches of one card, or of a few related ones, into the session's own branch (the main checkout; `worklist.py` and `words.py` refuse a linked worktree), close the records there (`worklist.py set L-<n> --state done --commit <sha of the work>`), commit the stores whole with the journal, open the pull request from that branch. For a second pull request at the same time close its record in a clean clone of its branch (clone, `set`, commit, fetch back). Do not cherry-pick a records commit (work list, words, journal) into another branch: it conflicts unless every earlier records commit of its branch goes first, in order (retro 0d704ee3). A record that stands in both branches is closed in that clone as above; any other store change stays in its own branch and lands with it. The cherry-pick a pre-push refusal names is for commits of the work.
- Open a pull request as a draft early: CI runs on a pull request, not on a push of a work branch.
- A cloud coordinator merges a pull request or pushes `main` only when its task or the owner's word says so; otherwise it marks the pull request ready and names it in its last message.
