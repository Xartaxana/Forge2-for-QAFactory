# Changelog of the forge

## 1.0.0-alpha.1

- This version replaces v0.9.0 whole: take it as a new copy, not as an update of that one.
- A project gets rules for a coordinating session and its workers, programs that keep the work list, your words and a journal as files beside the code, checks before a commit and before a push, and a board in the browser.
- A project gets a table of secret patterns for the commit check, and a list of every file of the release with its digest.
- An optional part, `api`: a session on another model, paid by an API key.
- An optional part, `other-vendor`: a second critic by another vendor's program, Codex.
- A start writes the CI workflow, sets the test folders, the calibration tool and the keys of the parts, and with `--origin` writes `forge/remote.json`.
