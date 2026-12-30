# The forge

The forge is a set of rules and small programs for building a product with AI coding agents. It is for a person who
has a product to build, wants agents to plan, write and review it, and wants to keep the say over what is meant and
over what cannot be undone. It keeps its records as files beside your code, in a git repository.

## What it needs

- git, 2.43 or newer for the check of merges
- Python 3.12; the check before a push also needs `python -m pip install -r forge/ci-requirements.txt`, run in your
  project once the forge stands there
- Claude Code or Codex

## Start

Get this repository into a folder outside your project. Your project is a git repository too; a new one starts with
`git init -b main`. Then one command prints a plan, and the same command with `--write` and the plan's code writes it:
the forge's files, your project's data file, its pages, its empty records and a CI workflow for GitHub. With
`--origin URL` it also writes `forge/remote.json`, which the check before a push needs. It says what is left to do, and
your own files are not overwritten. The commands, to run with your own values, the update and what to do at a stop are
on [install and update](forge/docs/install.md). A project that has the kit this one replaces, version 0.9.0 or older,
reads [move from the old kit](forge/docs/move-from-old-kit.md) first.

## Optional parts

Everything is the core but for two parts, which a release may leave out; where it has one, you add it with
`--part`:

- `api`: a session on another model, paid by an API key; what the session reads and writes goes to that model's
  service. A copy that has it holds the page `api.md` in its `forge`
  folder.
- `other-vendor`: a second critic by another vendor's program, Codex; what it reads goes to that vendor's service. A copy that has it holds the page
  `other-vendor.md` in its `forge` folder. A copy without it has no such program, and the session writes down that the
  step was skipped.

## Read further

- [What changed](forge/CHANGELOG.md)
- [How the forge works](forge/docs/README.md)
- [License](LICENSE)
