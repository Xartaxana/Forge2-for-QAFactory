# Move from the old kit

For a project with the old kit, whose rules are called `supervised-delegation`, at any version from v0.1.0 to v0.9.0.
You take the kit out by hand, then [install](install.md) the forge as into any repository.

Your agent reads this page and does the steps. A step that says **You** waits for your answer; the rest it does alone.
It needs git (2.43 or newer, for the check of merges), Python 3.12 as `python`, a POSIX shell (on Windows, Git Bash)
and the release in a folder outside the project. It runs every command from the top folder of the project, in the main checkout.

## 1. A branch, and the kit's git hooks off

**You** close the other agent sessions of the project, and stop a scheduled job that commits in this folder until the merge is done. Turn the kit's commit checks off, so that they stop no commit
from here on:

```sh
git config --unset core.hooksPath   # silent; where it was never set, only an exit code
git status --short
```

If you had hooks of your own in `.git/hooks`, they run again from here. Commit all your work on your main branch before you leave it; this page calls that branch `main`, put its own name there.
A file that git should not hold, such as one with a password, stays untracked. Only when your work is committed go on:

```sh
git switch -c move-to-forge
git fetch --no-tags <address> "+refs/tags/v*:refs/kit/v*"
git fetch --no-tags <address> 89ce7a60db62bcba52b3b459e68e81e3dc22c860:refs/kit/v0.9.0-fixes
```

`<address>` is the repository you took the kit from. The second fetch brings the kit's two fixes made after `v0.9.0`;
where it says `not our ref`, that repository does not have them: go on without.

**The way back**, before the merge: commit what stands on the branch. Then **You** run `git switch main` and
`git config core.hooksPath .githooks` in your own terminal: once the forge is in, it refuses an agent the switch.
`git branch -D move-to-forge` drops the whole move, and any other work committed on that branch.

## 2. The version

`docs/ADOPTION_LEDGER.md`, where you kept it, names it at `Kit snapshot revision`. A copy taken after a tag may match
a later one better, so you count the files equal to yours. A file committed with Windows line ends equals none. List such
files at the kit's paths first. `README.md` and the other three that the last filter drops are yours and keep theirs:

```sh
git for-each-ref --format='%(refname)' refs/kit | xargs -n1 git ls-tree -r --name-only | sort -u > .git/kit-paths.txt
git ls-files --eol | grep -E '^i/(crlf|mixed)' | cut -f2- | grep -x -F -f .git/kit-paths.txt |
  grep -v -x -E 'LICENSE|README.md|.gitignore|.gitattributes' > .git/kit-crlf.txt
wc -l < .git/kit-crlf.txt
```

If this prints more than 0, give those files plain line ends, and commit:

```sh
while IFS= read -r f; do
  tr -d '\r' < "$f" > .git/kit-lf.txt && cat .git/kit-lf.txt > "$f"; done < .git/kit-crlf.txt
git commit -q -a -m "Plain line ends in the files of the kit"
```

Then count, and take the last line:

```sh
for t in $(git for-each-ref --format='%(refname)' refs/kit); do
  echo "$( (git ls-tree -r HEAD; git ls-tree -r $t) | sort | uniq -d | wc -l) $t"; done | sort -n
```

A 0 there means that no file is the kit's as it was released: stop, and **You** hear of it. Below, `refs/kit/v0.9.0` stands
for the name in that line.

## 3. The kit's hooks and its block

Do this before you delete a file: with `tools/` gone, a kit hook fails with exit code 2, which Claude Code takes as
a refusal of the agent's call.

In `.claude/settings.json` take out every hook that the kit's file has, and an event left empty. Your own hooks and
permissions stay: `git diff refs/kit/v0.9.0 HEAD -- .claude/settings.json` shows what is yours. **You** hear of a hook
of yours that runs a kit program, one in `.claude/settings.local.json` too, which git does not track.

In `CLAUDE.md` the kit is the block from `<!-- BEGIN supervised-delegation policy` to
`<!-- END supervised-delegation policy -->`. Find your own lines inside it:

```sh
git show refs/kit/v0.9.0:CLAUDE.md > .git/kit-page.md
sed -n '/<!-- BEGIN supervised-delegation/,/<!-- END supervised-delegation/p' CLAUDE.md > .git/block.md
git diff --no-index --ignore-cr-at-eol .git/kit-page.md .git/block.md
```

The `+` lines are yours, the marker lines among them. Put yours into a new file `old-kit-notes.md`, then take the
block out, markers and all. A `CLAUDE.md` with no markers that differs from the kit's is a changed file of step 4.
Commit what you changed, end the session and start a new one.

## 4. The kit's files

Git tells three groups:

```sh
(git ls-tree -r HEAD; git ls-tree -r refs/kit/v0.9.0) | sort | uniq -d | cut -f2 > .git/kit-equal.txt
git diff --name-status --no-renames --diff-filter=M refs/kit/v0.9.0 HEAD   # the kit's, changed by you
git diff --name-status --no-renames --diff-filter=A refs/kit/v0.9.0 HEAD   # your own
```

**Equal to the kit's**: they go. `LICENSE`, `README.md`, `.gitignore`, `.gitattributes` and `.claude/settings.json`
stand at kit paths but are yours, and stay:

```sh
grep -v -x -E 'LICENSE|README.md|.gitignore|.gitattributes|.claude/settings.json' .git/kit-equal.txt > .git/kit-go.txt
git rm -q --pathspec-from-file=.git/kit-go.txt
```

**Changed**: read each first, `git diff refs/kit/v0.9.0 HEAD -- <file>`. **You** decide what of your change is kept:
it goes into `old-kit-notes.md`, and the file goes with `git rm`. A role file or a skill that stays where the forge
has one stays yours, and the forge's does not come. Not asked about, these stay: the five files above, `AGENTS.md`,
`CLAUDE.md` once its block is out, and your history in `DECISIONS.md`, `CURRENT_CONTEXT.md`, `logs/routing-log.jsonl` and `docs/`.

**Your own**: they stay, but some may serve the kit alone, such as tests of its tools or its exam sets. These files
name a kit program:

```sh
git ls-tree -r --name-only refs/kit/v0.9.0 -- tools gateway | sed -n 's|.*/\(.*\)\.py$|\1|p' > .git/kit-names.txt
git grep -l -w -F -f .git/kit-names.txt
```

The list is wider than the answer, and an exam set may name no program: read the list of your own too. **You** hear
each file of yours that would go, by name, before it goes.

Commit with `git add -u` and `git add old-kit-notes.md`. Files git does not track, such as `.env`, stay on the disk.

## 5. The forge

Follow [Install](install.md), from the folder it names: the plan, the write with its code, then "After the write".

- **You** make the first commit, in your own terminal, with the `git add` line that the write printed and `git commit`: with
  the forge in, an agent is refused both a `git add` of whole folders and a commit that does not name its files.
- A plan that says `the old kit is here` names what is left of it: `delegation.config.yaml` or
  `tools/journal_validator.py`, which every version has.
- The plan may say that a rule file is over its ceiling, a long `AGENTS.md` of yours for one. **You** give the number;
  write it into `forge/project/budgets.json` before the first push, as [The size of the
  rules](install.md#the-size-of-the-rules) says.
- Pages of your own may still send a reader to a file that went. List what went, then the lines that name it:

  ```sh
  git -c core.quotepath=off diff --name-only --no-renames --diff-filter=D main...HEAD > .git/kit-gone.txt
  git grep -n -F -f .git/kit-gone.txt -- ':!forge' ':!logs' | grep -v 'forge/BOOT.md'
  ```

  Correct the pages that you still follow. A record of the past, such as `DECISIONS.md`, stays as it was written.
- In the new session, move each line of `old-kit-notes.md` into a page of `forge/project/`, or drop it. **You** decide
  which. Delete the file and commit, with each file named after `--`: `git commit -m "<message>" -- <file> <file>`.
- The open items of `CURRENT_CONTEXT.md`, where you have it, become cards of the [work list](board.md): the agent adds each with
  `python -B forge/tools/worklist.py add`, whose `--help` names the fields. Then write at the head of the file that it is history now.
- The check `refs` also reads your own text: `CLAUDE.md`, `AGENTS.md`, the role files, the skills and the pages of `forge/project/`. A place named
  there by a line number, `log.md:120`, turns it red: name the entry by its heading or date. While the project has no card and
  no record yet, the check judges nothing, so look for such places now.
- The forge knows the main branch as `main`. Where yours has another name, **You** rename it before the push: first on
  GitHub, in the settings of the repository, then here with the three commands below. From then on its name is `main` in
  every command of this page, the way back too.

```sh
git branch -m <its name> main
git fetch origin
git branch -u origin/main main
```

Then check, and push the branch:

```sh
python -m pip install -r forge/ci-requirements.txt
python -B forge/tools/ci.py --local --head HEAD
```

`rule-cuts` says `cuts not judged`: the branch you came from holds no forge to compare with.

## 6. After the merge

**You** run `git switch main` and `git pull` in your own terminal: the forge refuses an agent the switch. Every other
clone of the project runs `git config --unset core.hooksPath` once, after it pulls; where the main branch was renamed, it
first runs the three commands of step 5. Drop the fetched kit and the lists:

```sh
git for-each-ref --format='delete %(refname)' refs/kit | git update-ref --stdin
rm -f .git/kit-*.txt .git/kit-page.md .git/block.md
```
