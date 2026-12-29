# Make the forge follow your project's ways

You may change any rule of the forge in your project. This page says what `forge/project/` is for, how to change
things, and how you see a mistake. A **rule** is something the agents are told, and no code checks that they obey it.
**Code holds** means that a program refuses or records it.

## What a new project holds

The five files in `forge/project/` are yours: an [update](install.md) leaves your text. In `project.json` alone it may add a
key that is new, fill the key of a part you add, and empty the key of a part that the release no longer has; its plan names
each.

| File | What it is for |
|---|---|
| `project.json` | facts about your project that the programs read |
| `models.json` | the model of each role: [how to change one](roles.md#changing-a-model) |
| `ROLES.md` | your own rules for the workers |
| `COORDINATOR.md` | your own rules for the session you talk to |
| `PRINCIPLES.md` | your own principles, numbered from 101 |

Fill first, yourself or by telling the session: the lines in angle brackets in `forge/BOOT.md`, which a session is
shown at its start, and in `COORDINATOR.md`; and in `project.json` the two texts of `board_areas` that begin
`Goal: write it` and `What the product is for`.

## Change a rule

To add a rule, write a line in your own file. To replace one of the forge's rules, change that line where it stands,
so that two lines do not say different things.

| Whose rule | To add one | To change the forge's |
|---|---|---|
| Every worker | under `## Worker duties` in `ROLES.md` | `CLAUDE.md` |
| One role | under `## scout`, `## builder`, `## critic` or `## designer` in `ROLES.md` | `.claude/agents/<role>.md` |
| The coordinating session | `forge/project/COORDINATOR.md` | `forge/COORDINATOR.md` |

`dispatch.py new` issues a task, and prints the role's section of `ROLES.md` into its launch text:
[your own lines for a role](roles.md#your-projects-own-lines-for-a-role). The other lines are read by rule.
After a change, start a new session.

Code watches the rule files. A change that takes out a rule's words can turn the check `rule-cuts` red, and the push is
refused. To see it after the commit, before the push:

```sh
python -B forge/tools/rule_cuts.py --base HEAD~1
```

```text
new: CLAUDE.md::Worker%20duties cut "critic review about 1800 words;" -- needs rule-cut: "<3+ words of it>" -- <W-n>, or rule-reworded: "<old>" -- "<new, 3+ words>"
```

The answer is a line in the commit message. `W-<n>` is the number of a record of your words: tell the session what you
want, and have it record your words and write the line.

```text
rule-cut: "critic review about 1800 words" -- W-<n>
```

`rule-reworded` is meant for the same rule in other words. Code does not judge whether the meaning stayed.

## What an update does with your change

| What you changed | What the update does |
|---|---|
| A file in `forge/project/`, or `forge/BOOT.md` | leaves it, but for the keys of `project.json` named above |
| A line of a page that is updated line by line, the release did not change that line | keeps your line; the release's other changes come in |
| The same line, and the release changed it too | stops, writes nothing, and shows yours, the delivered one and the release's |
| Another forge file | leaves yours; where the release's text changed, shows the difference |
| Nothing: a file you never touched, and the release no longer has it | deletes it; one you changed stays |

A page is updated line by line when its row in `forge/manifest.json` says `"by": "lines"`: `CLAUDE.md`, the role
files of both hosts and `forge/COORDINATOR.md` do. Most skills and programs do not. To answer a stop, see
[update](install.md#update). If you keep your line, the plan names the release's one after `does not come:`, and
after the write `forge/delivered/` holds the release's page. For another file that stays yours, the plan prints
`yours, the new version is not in:` with its path.

## The keys of project.json

Keep every key in the file. For "none" a list takes `[]`, not `null`; a key that may be empty otherwise takes `null`.

| Key | What it does |
|---|---|
| `chat_language` | the language the agents use with you, such as `en`; it needs a value |
| `board_areas` | the areas of [the board](board.md); the first is the default |
| `code` | your code folders and what judges each: [the words](checks.md#in-ci) |
| `protected_roots` | folders outside the repository, as absolute paths: a hook refuses a write there that the call itself names, not one inside a script |
| `product_design` | your design page, read before work on the product; `null`: none |
| `docs_data` | the file behind [the description of your product](product-description.md); `null`: nothing is judged |
| `results` | kinds of results that are texts, and [the page that judges each](road.md); `[]`: none |
| `journal_tokens` | `true`: the [journal](journal.md), kept in git, holds token counts; `false`: only the context in use, at a warning or a cut |

All keys and their meanings are the table `KEYS` in `forge/tools/project.py`. To check the file:

```sh
python -B forge/tools/project.py check
```

## Your own checks, limits and principles

In `forge/project/`, add a file of the same name as the forge's table. Its rows are added after the forge's.

- **A check** of your own and its **mechanism row**: `ci-jobs.json` and `mechanisms.json`, as shown
  under [in CI](checks.md#in-ci).
- **A limit**, or a higher ceiling for one of the forge's: `budgets.json`. For example:

  ```json
  {"ceilings": {"rules_worker": 70000},
   "rows": {"my_readme": {"unit": "bytes", "paths": ["README.md"], "ceiling": 2000}}}
  ```

  A higher ceiling also needs a commit line `ratchet-raise: budgets.json rules_worker -- W-<n>`.
  `python -B forge/tools/size_ratchet.py` prints each value and its ceiling.
- **A principle**: a line in `PRINCIPLES.md`, such as `- P101: the product works offline.`
  `python -B forge/tools/words.py check` refuses a number used twice and a cited number that does not exist.

## See your mistake

| Mistake | What you see |
|---|---|
| A wrong key | `key chat_langauge: unknown: remove it, or see KEYS in forge/tools/project.py` |
| A wrong value | `key first_task: must be a whole number from 1` |
| `null` for a list | `key names: null is not legal: ...; write [] for none` |
| Broken JSON | `forge/project/project.json: not valid JSON (...)` |
| No `project.json` | `forge/project/project.json: absent (door: restore it from git; ...)` |
| A row that the forge holds | `both hold the row rules_worker` |
| A role heading in another case, `## Builder` | the launch text says `role rules: not printed: ...: write "## Builder" as "## builder"` |
| A role heading of another word | the launch text has no `role rules:` line |

`project.py check` prints the first five. A session's start shows a line `project data:` for a wrong key or value.
With broken JSON, a wrong value of `secret_patterns`, or a table it names that cannot be read, the commit is refused. With any other wrong value the commit passes with a warning, and the push is refused.
A wrong value in `protected_roots` protects no folder until you mend it. On GitHub the job `project` runs the same check.

A path that is not there is printed as `not there:`, and the check stays green. A new project prints such lines for
folders it does not have yet. Read them after you write a path.

To run the CI jobs of a push without pushing, commit first: `python -B forge/tools/ci.py --local --head HEAD`. A job that
cannot be judged on your machine prints `not judged here`.
