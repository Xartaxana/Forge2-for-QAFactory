# Install and update

One command puts the forge into a git repository, and updates it later. Without `--write` it only prints a plan.

**You need** git (2.43 or newer, for [the check of merges](checks.md#in-ci)) with your name and email set, Python 3.12 that starts as `python` (the forge's hooks call it so),
Claude Code or Codex, and the release in a folder outside your project. Below it is `forge-release` and your project is
`my-project`, side by side. Run the commands from the folder that holds both.

## Install

For an empty project: `git init -b main my-project`. A repository with files is fine too; commit them first.

```sh
python -B forge-release/forge/tools/install.py my-project --session first --chat-language en --product "My product"
python -B forge-release/forge/tools/install.py my-project --session first --chat-language en --product "My product" --write CODE
```

The first command prints the plan. It ends with `plan code:`. The second writes it: put the code for `CODE`. If
the plan is no longer the same, nothing is written and you get the new one.

`--session` is one word of Latin letters, digits, `-` and `_`. `--chat-language` is the agents' language with you.
`--origin URL` writes `forge/remote.json`, which the check before a push needs; else the command says what to write.

**Your own files stay.** `CLAUDE.md` and `AGENTS.md` keep your text, with the forge's rules below. Your `.gitignore`
lines and your keys and hooks in `.claude/settings.json` stay. If an ignore line of yours hides the forge's
journal in `logs/journal`, the plan names the line and says what to do: the journal belongs in your commits. Your
`ci.yml` stays; the forge's workflow is then `forge-ci.yml` beside it. If yours has a job `all-green`, rename it: GitHub
cannot tell two checks of one name apart.
If you have hooks in `.git/hooks`, or your own `core.hooksPath`, the plan says how to call the forge's from them. Where
`core.hooksPath` names no folder, it gives the command that takes the setting out.

**The old kit.** A project with the rules called `supervised-delegation` takes them out first: see [Move from the old
kit](move-from-old-kit.md).

## After the write

1. Commit. The command prints the `git add` line. You commit; the forge does not.
2. End every agent session open in the project and start a new one. Codex runs the forge's hooks only after you have reviewed
   them in it; for cloud sessions see [forge/CLOUD.md](../CLOUD.md). Where you have no hooks of your own, git runs
   the forge's checks before a commit and a push from that first session on. Else they run only once yours call them.
3. Fill the lines in angle brackets in `forge/BOOT.md` and in the pages of `forge/project/`.
4. Before the first push, in `my-project`: `python -m pip install -r forge/ci-requirements.txt`. The checks before a push
   know the main branch as `main`; if yours has another name, rename it: `git branch -m <its name> main`.
   If it is on GitHub already, rename it there first, in the settings of the repository; after the command above run
   `git fetch origin` and `git branch -u origin/main main`.
5. On GitHub, make the check `all-green` required for `main`. Until then a red run stops no merge. From then on GitHub also refuses
   a direct push to `main` of a commit that has no green run, a scheduled job's too. An account that may bypass the rule is
   not refused: in a branch protection rule that is every administrator, unless you turn on `Do not allow bypassing the above
   settings`. Where the job is refused, let it push a branch and open a pull request, or leave the check not required.
   GitHub's free plan does not enforce this in a private repository, even where the settings let you write the rule: there, look at
   `all-green` yourself before each merge and after each push to `main`.
   Turn on `Automatically delete head branches` in the settings of the repository too: GitHub then removes a branch as soon as its
   pull request is merged. Without it some stay: a cloud session may not delete a branch.
6. Every other machine that pushes needs the same git and Python, and the packages of step 4. Run this there, in the project's folder, under the
   account that pushes; it uses the `python` that git finds: `git -c 'alias.p=!python' p -m pip install -r forge/ci-requirements.txt`.
   Git runs the forge's checks in that clone only after the first agent session there (step 2). From then on a push takes longer, and a
   red check stops it. A scheduled job's commits then stay on that machine: look for a failed push in its log.

**Undo:** commit, then `git revert HEAD`. A write that stops half way prints its undo.

## Update

Put the new release into a new folder, commit your work, and run its command without the three install options:

```sh
python -B new-release/forge/tools/install.py my-project
python -B new-release/forge/tools/install.py my-project --write CODE
```

A rule page (`CLAUDE.md`, the role pages, the coordinator rules) is updated line by line: your lines stay and the
release's changes come in. The two hook files, `.claude/settings.json` and
`.codex/hooks.json`, are joined by key and hook. The Codex role files and `.codex/config.toml` are updated line by line
too. If you changed one of them under 1.0.0-alpha.1, take 1.0.0 before any later version: a later one may leave that
file as yours. A model name never stops an update: the names in your `forge/project/models.json` stay, and the plan
says when the release has a new default. A file that the release no longer has goes if you never changed it. An older
release than yours is refused.

**A stop.** A line that you changed and the release changed too stops the run. It exits with 1, writes nothing, and
prints the page, the line (a hook file has none) and three texts: yours, the delivered one, the release's. Answer in one of two ways.

- Take the release's line: put it into your page, commit and run again. If it still waits, use the other way.
- Keep your line, or a new text that you put there and committed: add `--keep-mine`. The plan shows what does not come
  and gives a code; write with `--keep-mine --write CODE`.

## What stays yours

- Your own files, `forge/project/`, `forge/BOOT.md`, your work list and records. In `forge/project/project.json` alone the
  update may add a key, or fill or empty the key of a part; the plan names each. A project that has no `models.json` yet
  gets one, made from the models that its files name.
- A forge program that you edited. The update leaves it. It shows the difference where the release's text is not
  the one your copy grew from; else it only names the file as yours.
- A forge file that you deleted. It is not brought back.
- `forge/delivered/` holds each rule page as delivered, `forge/manifest.json` lists the release's files. Edit neither.

**Parts.** A plain install brings the core, and the plan names the parts of this release that it leaves out. To add one, at the install or
later, add `--part ID` to both commands, for example `--part api`.

## The size of the rules

The forge limits how long the rule files may be. If your rules push one over, the plan says so, for example
`rules_worker: 65138 of 50000`. Before the first push, put your limit into `forge/project/budgets.json`:

```json
{"ceilings": {"rules_worker": 70000}}
```

Any later raise, after an update too, needs a commit line that names your recorded word; the check prints it.
