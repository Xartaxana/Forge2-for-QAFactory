# Changelog of the forge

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
