# Move from the old kit

For a project that has the old kit, whose rules are called `supervised-delegation`, at any version from v0.1.0 to
v0.9.0. You take the kit out by hand, then [install](install.md) the forge as into any repository.

Your agent reads this page and does the steps. A step that says **You** waits for your answer; the rest it does alone.
It needs git, Python 3.12 as `python`, a POSIX shell (on Windows, Git Bash), the release in a folder outside the
project, and it runs every command from the top folder of the project, in the main checkout.

## 1. A branch, and the kit's git hooks off

Commit your work. **You** close the other agent sessions of the project.

```sh
git switch -c move-to-forge
git config --unset core.hooksPath
git fetch --no-tags https://github.com/Xartaxana/Supervised-Delegation \
  "+refs/heads/main:refs/kit/main" "+refs/tags/v*:refs/kit/v*"
```

`git config` prints nothing; where the value was never set it only exits with a code. The kit's commit checks are off
from here, so they do not stop the commits of the move.

**The way back**, from any step before the merge: commit what stands on the branch, then `git switch main` and
`git config core.hooksPath .githooks`. `git branch -D move-to-forge` drops the whole move.

## 2. The version

`docs/ADOPTION_LEDGER.md` names it at `Kit snapshot revision`, where you kept that file. The kit's `main` holds fixes
made after `v0.9.0`, so count the files equal to yours and take the last line:

```sh
for t in $(git for-each-ref --format='%(refname)' refs/kit); do
  echo "$( (git ls-tree -r HEAD; git ls-tree -r $t) | sort | uniq -d | wc -l) $t"; done | sort -n
```

Below `refs/kit/v0.9.0` stands for the name that line gives, `refs/kit/main` for example.

## 3. The kit's hooks and its block

Do this before you delete a file: with `tools/` gone, a kit hook fails with exit code 2, which Claude Code takes as
a refusal of the agent's call.

In `.claude/settings.json` take out every hook that the kit's own file has, and an event that is left empty. Your own
hooks and permissions stay. To see what is yours in it: `git diff refs/kit/v0.9.0 HEAD -- .claude/settings.json`.
**You** hear of a hook of yours that runs a kit program.

In `CLAUDE.md` the kit is the block from `<!-- BEGIN supervised-delegation policy` to
`<!-- END supervised-delegation policy -->`. Find your own lines inside it:

```sh
git show refs/kit/v0.9.0:CLAUDE.md > .git/kit-page.md
sed -n '/<!-- BEGIN supervised-delegation/,/<!-- END supervised-delegation/p' CLAUDE.md > .git/block.md
git diff --no-index --ignore-cr-at-eol .git/kit-page.md .git/block.md
```

The lines with `+` are yours; the marker lines show among them. Put yours into a new file `old-kit-notes.md`, then
take the block out, markers and all. A `CLAUDE.md` with no markers that differs from the kit's is a file that you
changed (step 4).

Commit both files, end the session and start a new one.

## 4. The kit's files

Three groups, told by git:

```sh
(git ls-tree -r HEAD; git ls-tree -r refs/kit/v0.9.0) | sort | uniq -d | cut -f2 > .git/kit-equal.txt
git diff --name-status --no-renames --diff-filter=M refs/kit/v0.9.0 HEAD   # the kit's, changed by you
git diff --name-status --no-renames --diff-filter=A refs/kit/v0.9.0 HEAD   # your own
```

**Equal to the tag**: they go. `LICENSE`, `README.md`, `.gitignore`, `.gitattributes` and `.claude/settings.json`
stand at kit paths but are yours, and stay:

```sh
grep -v -x -E 'LICENSE|README.md|.gitignore|.gitattributes|.claude/settings.json' .git/kit-equal.txt > .git/kit-go.txt
git rm -q --pathspec-from-file=.git/kit-go.txt
```

**Changed**: read each one first, `git diff refs/kit/v0.9.0 HEAD -- <file>`. **You** decide what of your change is
kept: it goes into `old-kit-notes.md`, and the file goes with `git rm`. A role file or a skill that stays at a path
the forge uses stays yours, and the forge's does not come. These stay as they are: the five files named above,
`CLAUDE.md` and `AGENTS.md` once the block is out, and your history, `DECISIONS.md`, `CURRENT_CONTEXT.md`,
`logs/routing-log.jsonl` and `docs/`.

**Your own**: they stay. Some may serve the kit alone, such as tests of its tools or its exam sets. These name a kit
program:

```sh
git ls-tree -r --name-only refs/kit/v0.9.0 -- tools gateway | sed -n 's|.*/\(.*\)\.py$|\1|p' > .git/kit-names.txt
git grep -l -w -F -f .git/kit-names.txt
```

The list is wider than the answer: history and pages name the programs too. **You** hear each file that would go, by
name, before it goes; exam sets may name no program, so the list of your own is read for them.

Stage and commit: `git add -u` and `git add old-kit-notes.md`. Files that git does not track, such as a gateway's
database or `.env`, stay on the disk.

## 5. The forge

Follow [Install](install.md): the plan, then the write with its code, then "After the write".

- A plan that says `the old kit is here` still finds `tools/install_parity.py`.
- The plan may say that a file of rules is over its ceiling, a long `AGENTS.md` of yours for one. **You** give the
  number; write it into `forge/project/budgets.json` before the first push, as [The size of the
  rules](install.md#the-size-of-the-rules) says.
- After the new session, move each line of `old-kit-notes.md` into a page of `forge/project/`, or drop it. **You**
  decide which. Delete the file and commit.

Then check, and push the branch:

```sh
python -m pip install -r forge/ci-requirements.txt
python -B forge/tools/ci.py --local
```

`rule-cuts` says `cuts not judged` here: the branch you came from holds no forge to compare with.

## 6. After the merge

Every other clone of the project runs `git config --unset core.hooksPath` once, after it pulls. Drop the fetched kit:

```sh
git for-each-ref --format='delete %(refname)' refs/kit | git update-ref --stdin
```
