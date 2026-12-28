# The forge

The forge is a set of rules and small programs for building a product with AI coding agents. It is for a person who
has a product to build, wants agents to plan, write and review it, and wants to keep the say over what is meant and
over what cannot be undone. It keeps its records as files beside your code, in a git repository.

## What it needs

- git
- Python 3.12; the check before a push also needs `python -m pip install -r forge/ci-requirements.txt`, once the files
  below are copied
- Claude Code or Codex

## Start

Copying overwrites your files of the same name. So if you have your own `CLAUDE.md`, `AGENTS.md`, `.gitattributes`,
`.gitignore`, `.claude` or `.codex`, first move them out of the folder of your project.

Then copy the files of this release into that folder, the hidden ones too (`.claude`, `.codex`, `.gitattributes`,
`.gitignore`). Leave out this page and the license file at the top, which belong to this repository (the license also
travels with the forge, in its own folder), and the folder `.git` if you cloned the release.

Then bring back what you moved out:

- The lines of your two git files go under the line `# project lines` of the new ones. Leave out a line that hides
  `logs/`: the forge keeps its journal there.
- Your rules for the agents go into `forge/project/ROLES.md`, under `## Worker duties`, once the second command below
  has written that file.
- What you had in `.claude` and `.codex` under names the forge does not use goes back as it was. From a file the forge
  has too, such as `.claude/settings.json`, add your own lines to the forge's file.

Then, with your own values:

```sh
git init -b main
python -B forge/tools/start_project.py --session first --chat-language en --product "My product"
python -B forge/tools/project.py check
```

The first command is for a folder that is no git repository yet. The second writes your project's data file, its
pages, its empty records and a CI workflow for GitHub (`.github/workflows/ci.yml`, or `forge-ci.yml` beside yours),
says what is left to do, and overwrites nothing. With `--origin URL` it also writes `forge/remote.json`, which the
check before a push needs.

## Optional parts

Everything is the core but for two parts, which a release may leave out:

- `api`: a session on another model, paid by an API key. A copy that has it holds the page `api.md` in its `forge`
  folder.
- `other-vendor`: a second critic by another vendor's program, Codex. A copy that has it holds the page
  `other-vendor.md` in its `forge` folder. A copy without it has no such program, and the session writes down that the
  step was skipped.

## Read further

- [What changed](forge/CHANGELOG.md)
- [How the forge works](forge/docs/README.md)
- [License](LICENSE)
