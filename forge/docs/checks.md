# What checks the work

"By rule" marks what no code holds.

## Four moments

```mermaid
flowchart TD
  work["An agent works"] --> commit{"git commit: does the commit hook pass?"}
  commit -- "no" --> work
  commit -- "yes" --> push{"git push: does the push hook pass?"}
  push -- "no" --> work
  push -- "yes" --> where{"Is it a pull request, or a push to main, release or a v* tag?"}
  where -- "no" --> quiet["CI does not start by itself"]
  where -- "yes" --> green{"On GitHub: is all-green passing?"}
  green -- "no" --> work
  green -- "yes" --> done["The checks in CI passed"]
```

| Moment | Looked at | Refused | Only said or recorded |
|---|---|---|---|
| While an agent works | its tool calls | a write into a folder you list as protected (a new project lists none); in the main checkout, `git switch`, `git add -A` and a `git commit` that names no files; there too, while changes are not committed, git commands that can lose work, such as `git stash`; a worker past its limit of tokens or time | warnings near a limit; a record of worker launches |
| At a commit | staged files | a secret | warnings |
| At a push | what is pushed | the steps below | warnings, for example about a page not edited |
| On GitHub | the pull request or push | a merge while `all-green` is red, and a direct push to `main` of a commit with no green run, once you make that check required; not for an account that may bypass the rule, nor in a private repository on GitHub's free plan | red jobs; measurements with no ceiling |

The first row holds in Claude Code, and in Codex once you have reviewed its hooks there; in Codex no launch is recorded by a hook. A hook that cannot judge a call can let it through.

## At a commit and at a push

The commit hook, the push hook and CI look for secrets by one table, the file that the key `secret_patterns` of
`forge/project/project.json` names, `forge/secret-patterns.yaml` in a new project. A table that cannot be read refuses the
commit and the push. The push hook goes in this order and stops at the first refusal:

1. `forge/remote.json` must be there; another remote than your `origin` needs a line
   `owner-word: «your words» YYYY-MM-DD` in the pushed commit; where the commit is public, «go-ahead given» may stand
   in place of your words.
2. Branches and tags under `local/` stay on your machine, as does history reachable only from them or from
   `refs/original/`, where git keeps what a rewrite replaced. History with a root commit listed in `old_roots` of
   `forge/remote.json` is refused. A shallow clone,
   or one with no `main` branch, is refused.
3. A secret in the pushed commits.
4. If your project names a folder of measurements, pushing it needs your clearance.
5. A release tag or branch needs the `owner-word:` line.
6. The CI jobs, except those marked `"local": false`, such as the tests.

A refusal prints what it found and a line `door:` with the way out.

Git runs these hooks when `core.hooksPath` points at `forge/hooks/git` of your main checkout. The start of a session
sets it only when it is not set and `.git/hooks` holds no hook of yours. With one there it stays unset, and the start line
names your hooks. If your project has set its own path, it stays, and the start line says `hooksPath wrong`, with the command
that takes the setting out where no such folder stands. In both cases
these checks run only if your hooks call them.

To see that they run, look for `gates: ok` when you commit; the start line reads only the settings. A commit on `main` of your main
checkout also prints which check to run next. On Linux and macOS git skips a hook
file that is not executable.

## In CI

`all-green` is red when the list of jobs or a job fails. By rule it is the one required check.
Requiring it is a change of your GitHub settings, which [is yours to decide](README.md#where-you-decide).

A new project's jobs, each with what makes it red:

- `tests`: a failing test.
- `lint`: a new pyflakes finding.
- `clone`: copied code.
- `crap`: a function too complex for its test coverage.
- `size`: a size over its ceiling, or a new mechanism with no price.
- `suppress`: a new comment that silences a checker.
- `vulture`: new unused code.
- `secrets`: a secret in the commits that a pull request, or a push to `main`, brings; on the first push of the
  default branch, or a forced one whose old commit is gone, in its whole history. So push `main` before any other branch: GitHub makes the first branch it gets the
  default, and while another one is, a first push of `main` is read only in part.
- `words`: a citation of a record or principle that does not exist.
- `rule-cuts`: rule text removed without a stated reason.
- `worklist`: a damaged work list, or a task in it with no priority.
- `refs`: a reference that leads nowhere, or one by a line number such as `log.md:120`, in the files that `forge/refs.json` and its twin in `forge/project/` name.
- `landing`: a file or change lost in a merge, or a conflict marker left in. It needs git 2.43 or newer once a merge is judged.
- `product-docs`: a generated block that differs from its source.
- `project`: a wrong key or value in `forge/project/project.json`.
- `models`: a role's model that differs between `forge/project/models.json` and the file a host reads, or a fault in that file.

At first `tests` runs the forge's own tests, and `clone`, `crap`, `suppress` and `vulture` pass as `not judged`. To have
your code judged, name its folder in `code` of `forge/project/project.json` with the words `ratchet` (for `lint`,
`clone`, `crap`), `suppress` or `dead-code`; your tests with `tests`.

For a check of your own, write `forge/project/ci-jobs.json`:

```json
[{"id": "my-check", "command": "python -B tools/t.py", "card": "none", "state": "built", "local": false}]
```

`"local": false` leaves it out at a push. The job also needs a row with the id `ci:my-check` in `forge/project/mechanisms.json`, or the job `size` is red: see
[the price of a mechanism](#the-price-of-a-mechanism). Removing the job later needs a commit line `retire-job: my-check -- <reason>`.

## Known faults and size limits

A list in `forge/baselines/`, such as `lint.json`, names old faults with reasons; a new project has none. A listed fault
stands, a new one is red. A row whose fault is gone is red too; the tool's `--update` removes it. It takes the last
row out only with `--record <id>` beside it, and the commit then needs a line `ratchet-raise: <file> clear -- <id>`. The tool
does not empty a list while a folder named in `code` is not there: name the folder's new place first. A list names the
folders it was made for in `roots`, under `basis`: when you change them in `code`, change them there too, with a commit
line `ratchet-raise: <file> basis -- <id>`. Adding a row to a list that the base already has needs a commit line
`ratchet-raise: <file> <row> -- <id>`, naming a record of your words or of a decision. A brand new list goes in without
one. For `suppress` and `vulture`, `--update --record <id>` also writes down every fault it finds now, so read the list
before you commit it; a silenced check in the product's code needs a record of your words.

`forge/budgets.json` limits the size of the rule files and of `forge/BOOT.md`, among others. By rule a higher limit
waits for you. Code asks for the same line with a record of your words; a decision is refused. By rule, a passed limit is
answered first by moving or joining text, and a rule is cut to fit only on your word: see
[its skill](../../.claude/skills/boot-diet/SKILL.md).

## The price of a mechanism

A new CI job, a new hook, a shell script in `forge/tools/`, a JSON file directly in `forge/`, `forge/hooks/` or
`forge/project/`, or a YAML file directly in `forge/` needs a row in `forge/mechanisms.json` or
`forge/project/mechanisms.json`: `id`, what it `protects`, its `origin`, its `cost`, who `pays`, what would `detector`
its failure and what stops a `skip`. Code holds that the answers are there, not that they are true. A script of your own
is not counted unless its folder has the word `mechanism` in `code`.

## Tests

By rule (`forge/TESTING.md`), tool code is tested, text is not. An expected value comes from the spec, a rule or your
word, never from the code under test. A branch has no more new test lines than code lines; a test line only moved, renamed or reworded in place is not new. The `size` job prints how many lines
of tests and of code it finds, and judges neither. It counts only folders that `code` names with the words `test-lines`,
`product-lines` or `go`; with none named, both are 0. By rule a critic also breaks new code on purpose, at most three times, to see whether a test fails
(`mutate_once.py`).

## What no program checks

- How a commit message is written, beyond lines such as those above.
- The language of a release text.
- The size of an agent's report.
- Whether a sentence on a page is true.
- Whether your host really runs its hooks: the start line reads only what `.claude/settings.json` wires.

## When a check says no

```mermaid
flowchart TD
  no["A check says no"] --> stay{"Should what it found stay?"}
  stay -- "no" --> mend["Mend it"]
  stay -- "yes" --> takes{"Does the check take a reason?"}
  takes -- "yes" --> name["Give it: the line or record it names"]
  takes -- "no" --> ask["Ask"]
```

`git commit --no-verify` and `git push --no-verify` skip the git hooks, not CI. CI is still red for a secret in a pull
request, but by then the secret has left your machine. No CI job repeats steps 1, 2, 4 and 5 of the push.
