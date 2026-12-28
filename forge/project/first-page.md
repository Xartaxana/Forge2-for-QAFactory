# The forge

The forge is a set of rules and small programs for building a product with AI coding agents. It is for a person who
has a product to build, wants agents to plan, write and review it, and wants to keep the say over what is meant and
over what cannot be undone. It keeps its records as files beside your code, in a git repository.

## What it needs

- git
- Python 3.12
- Claude Code or Codex

## Start

Copy the files of this release into the folder of your project, without this page and the license file at the top,
which belong to this repository (the license also travels with the forge, in its own folder). Then, with your own
values:

```sh
git init -b main
python -B forge/tools/start_project.py --session first --chat-language en --product "My product"
python -B forge/tools/project.py check
```

The first command is for a folder that is no git repository yet. The second writes your project's data file, its
pages and its empty records, says what is left to do, and overwrites nothing.

## Optional parts

This version has none: every file is the core.

## Read further

- [What changed](forge/CHANGELOG.md)
- [How the forge works](forge/docs/README.md)
- [License](LICENSE)
