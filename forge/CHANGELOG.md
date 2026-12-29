# Changelog of the forge

## 1.1.0

- The token spend page adds up several computers and cloud sessions. Each sends its counts to a private git repository that
  you name, and fetches those of the others; the page shows the spend by device too. No word of a conversation is sent, and
  with no repository named the counts of this page stay on your computer. How to set it up: `forge/docs/spend-devices.md`.
- The counts of a conversation are kept after its host deletes the transcript.
- The board has a button that refreshes the token spend page, and a link to the page.
- The close of a session counts and sends. The start of a session says when a computer with the setting has not sent for over
  a day.
- One command, `to_main.py`, lands an accepted branch: it pushes, opens the pull request, waits for the checks of that very
  commit, merges, and removes the branch on GitHub and its worktree, or says why one of them is left. It stops when an accept
  is missing, a check is red or the pull request is a draft.
- The start of a session no longer removes a worktree that holds another worktree in its folder.
- `forge/CLOUD.md` says where the setup script of a cloud environment is set; two cloud sessions measured that the
  environment it builds is kept.

## 1.0.0

- One file, `forge/project/models.json`, names the model of every role, for Claude Code, for Codex and for paid services.
  `python -B forge/tools/models.py apply` carries it into the files the hosts read; a check before a push finds a difference.
  A project that has no such file gets one at its update, made from the models it uses.
- An update changes no model that your project names; the plan says when the release has a new default.
- The Codex role files and `.codex/config.toml` are updated line by line, as the Claude pages are.
- The part `api` serves several paid services in one run, each with its own key; a role names its service and model.
- The pages on the install, the move from the old kit, the checks and the part `api` say more of what a project meets.

## 1.0.0-alpha.1

- This version replaces v0.9.0 whole: take it as a new copy, not as an update of that one.
- A project that has the old kit is moved by hand, as the page `forge/docs/move-from-old-kit.md` says. A push over a
  branch that holds no forge is not judged for cut rules.
- One command, `install.py`, puts the forge into a git repository, empty or with files of your own. It prints a plan
  first and writes only with that plan's code; your own lines, keys and hooks stay.
- The same command updates a project to a later release. Rule pages are updated line by line. A line that you and the
  release both changed stops the run: you take the release's line, or keep yours with `--keep-mine`.
- A project gets rules for a coordinating session and its workers, programs that keep the work list, your words and a journal as files beside the code, checks before a commit and before a push, and a board in the browser.
- A project gets a table of secret patterns for the commit check, and a list of every file of the release with its digest.
- A page of your token spend, `spend.py`: by agent, model, project and day, and what lay in the context. It is made on
  your computer, outside git, and only when you ask.
- Work in cloud sessions: `worklist.py take` reserves the cards of a cloud session in a branch of your repository, and
  its token counts go into the journal, from where the spend page takes them. A project can keep them out of the journal.
- Pages in `forge/docs` on how each part works: the road of a product, the roles, a session's start and close, the
  board, the journal, the memory, the checks.
- An optional part, `api`: a session on another model, paid by an API key.
- An optional part, `other-vendor`: a second critic by another vendor's program, Codex.
- A start writes the CI workflow, sets the test folders, the calibration tool and the keys of the parts, and with `--origin` writes `forge/remote.json`.
