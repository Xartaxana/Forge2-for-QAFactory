# Install and update

One command puts the forge into a git repository, and updates it later. Without `--write` it only prints a plan.

**You need** git with your name and email set, Python 3.12, Claude Code or Codex, and the release in a folder outside
your project. Below it is `forge-release` and your project is `my-project`, side by side. Run the commands from the
folder that holds both.

## Install

For an empty project: `git init -b main my-project`. A repository with files is fine too; commit them first.

```sh
python -B forge-release/forge/tools/install.py my-project --session first --chat-language en --product "My product"
python -B forge-release/forge/tools/install.py my-project --session first --chat-language en --product "My product" --write CODE
```

The first command prints the plan. It ends with `plan code:`. The second writes it: put the code for `CODE`. If
anything changed in between, nothing is written and you get a new plan.

`--session` is one word of Latin letters, digits, `-` and `_`. `--chat-language` is the agents' language with you.
`--origin URL` writes `forge/remote.json`, which the check before a push needs; else you write it yourself.

**Your own files stay.** `CLAUDE.md` and `AGENTS.md` keep your text, with the forge's rules below. Your `.gitignore`
lines and your keys and hooks in `.claude/settings.json` stay. Your `ci.yml` stays; the forge's workflow is then
`forge-ci.yml` beside it. If yours has a job `all-green`, rename it: GitHub cannot tell two checks of one name apart.
If you have hooks in `.git/hooks`, the plan says how to call the forge's from them.

## After the write

1. Commit. The command prints the `git add` line. You commit; the forge does not.
2. End every agent session open in the project and start a new one. git runs the forge's checks before a commit and
   a push from that first session on.
3. Fill the lines in angle brackets in `forge/BOOT.md` and in the pages of `forge/project/`.
4. Before the first push, in `my-project`: `python -m pip install -r forge/ci-requirements.txt`.
5. On GitHub, make the check `all-green` required for `main`. Until then a red run stops no merge.

**Undo:** commit, then `git revert HEAD`. Before the commit, `git stash push --include-untracked` puts it all aside,
your other uncommitted files too (`git stash pop` brings it back). A write that stops half way prints its undo.

## Update

Put the new release into a new folder, commit your work, and run its command without the three install options:

```sh
python -B new-release/forge/tools/install.py my-project
python -B new-release/forge/tools/install.py my-project --write CODE
```

A rule page (`CLAUDE.md`, the role pages, the coordinator rules) is updated line by line: your lines stay and the
release's changes come in. The hook files are joined by key and hook.

**A stop.** A line that you changed and the release changed too stops the run. It exits with 1, writes nothing, and
prints the page, the line and three texts: yours, the delivered one, the release's. Answer in one of two ways.

- Put the text you want into that line of your page: the release's, yours or a third. Commit and run again. If it
  still waits, use the other way.
- Keep your line: add `--keep-mine`. The plan shows what does not come and gives a code; write with
  `--keep-mine --write CODE`.

## What stays yours

- Your own files, `forge/project/`, `forge/BOOT.md`, your work list and records.
- A forge program that you edited. The update leaves it and shows the difference every time.
- A forge file that you deleted. It is not brought back.
- `forge/delivered/` holds each rule page as delivered, `forge/manifest.json` lists the release's files. Edit neither.

**Parts.** A plain install brings the core, and the plan names the parts left out. To add one, at the install or
later, add `--part ID` to the command, for example `--part api`.

## The size of the rules

The forge limits how long the rule files may be. If your rules push one over, the plan says so, for example
`rules_worker: 65138 of 50000`. Before the first pull request, put your limit into `forge/project/budgets.json`:

```json
{"ceilings": {"rules_worker": 70000}}
```

A later raise of that number needs a line in the commit message that names your recorded word; the check prints it.
