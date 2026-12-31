# Collect

This page is about reporting on the light test factory itself: how your words and notes of its faults are recorded, and how they are gathered into one file that you may send to its developers. The overview of the product is [here](../README.md).

## What it is for

The program `factory` keeps records about its own work in `.light-factory/collect/`, below your project. Some you add, through two commands that take a text from a file. Some a free request adds by itself. A third command, the pack, gathers them into one new file.

The pack sends nothing. You read the file and send it yourself if you wish.

You do not have to type the commands. The chat command `qa-collect`, described below, tells the agent in your chat how to run them.

## Your words

`factory collect words --file <file>` stores the text of a file as your words.

- **Reads** the file you name. A relative path is taken from the folder the command runs in.
- **Writes** `.light-factory/collect/words/<time>-<n>-request.txt`: your text with the secrets the program recognises replaced by `<secret>` and the mail addresses it recognises by `[masked]`.
- **Prints** nothing when the text needed no change. Otherwise it prints "A secret or a mail address was removed from your words."
- The command does not change or delete the file you name. If it holds a secret, remove it yourself.

It refuses these, and writes no record of your words then.

| Case | Message |
|---|---|
| the file cannot be opened | "the words file `<path>` cannot be read: `<cause>`" |
| the file is empty or holds blank space alone | "the words file is empty; write the words in it" |
| the file is larger than 1 MiB | "the words file is over 1048576 bytes; send shorter words" |
| the text grows past 1 MiB when cleaned | "the words with secrets removed exceed 1 MiB: send shorter words" |
| the text is not UTF-8 or holds a NUL byte | "input must be UTF-8 without NUL" |
| a secret is still found after cleaning | "redacted words still contain sensitive data" |

## A note of a fault

`factory collect finding [--kind <word>] [--task <id>] --file <file>` stores one note about a fault of the factory. A note can be written for a request, with `--task`, or without one.

- **Reads** the file you name, as above.
- **Writes** `.light-factory/collect/findings/<time>-<n>.json` with the text, the kind, the request id, the program's version and the time. The text is cleaned of the secrets and mail addresses the program recognises, in the same way as your words.
- **Prints** "A secret or a mail address was removed from your sentence." when the text changed. A change of blank space at the two ends is not counted.

The kinds the program knows are `broken`, `poor_result`, `no_page` and `missing`. Another word is kept, cleaned and cut at 40 characters. With no `--kind` the note says `other`.

The id after `--task` is checked for its form, not for whether such a request exists. For example, a slash in it is refused.

A file that cannot be opened, is empty or is larger than 1 MiB is refused as for your words, and the message speaks of the finding. An empty file, for one, gives "the finding file is empty; write the finding in it". A file that is too large ends with "send a shorter sentence". Text that is not UTF-8 gives the same message as for your words. If a secret is still found after cleaning, the message is "secret detected: mask the value before recording it".

## When a command is typed wrong

A missing `--file`, an unknown flag or an unknown word after `collect` is refused. The message starts "collect takes words --file <file>, finding with --file <file>, or pack" and goes on with the forms of the three commands.

After `factory stop`, the three commands are refused until you lift the stop. The refusal says so and names `factory stop --lift`.

## The pack

`factory collect pack [--questions <word>]` makes the file you can send.

The word after `--questions` is a note about whether you were asked for your view; the chat command uses `answered`, `declined` or `not_asked`. The program does not check it. It cleans it, cuts it at 40 characters, and writes `not_said` when you give none.

### What it reads

Inside `.light-factory/collect/`, it reads the records in `words/`, `findings/`, `paths/`, `doubt/` and `return/`, the project number in `project.txt` and the `.gitignore`.

It also reads, for the figures about your free requests:

- the request journal, `.light-factory/requests/journal.jsonl`;
- the stage record `stages.jsonl` and the plan `plan.json` of requests in `.light-factory/free/<id>/`;
- the session files of the agent host, outside your project, for token counts. For Claude Code the package looks under `~/.claude/projects/`, for Codex under `~/.codex/sessions/`;
- the price list of the package and, if you keep one, your correction `.light-factory/dashboard/rates.yaml`.

It asks git which files of `collect/` the repository already holds.

A request can be priced only when the program finds the session file of the chat that ran it and can read it, and the price list or your correction holds the model. When no file is found, a file is not read whole or a model has no price, the price is missing or incomplete, and words beside it say so. In a trial, requests run outside a chat, with no session id, were marked as unmeasured.

### What the file holds

It is written to `.light-factory/collect/pack/<time>-<n>-<project number>.json`.

| Part | In plain words |
|---|---|
| `schema`, `about` | the form of the file and a short note to whoever opens it |
| `factory_version`, `project`, `made_at` | the program's version, a random number for this project, when the file was made |
| `from`, `to` | the earliest and latest record time, empty with no records |
| `questions` | the word of `--questions` |
| `left_out` | how many entries of `collect/` were left out; a folder that was left out counts as one, and earlier pack files are not counted |
| `words` | your words |
| `findings` | the fault notes, without the request id |
| `paths` | the steps a request took: actions, craft pages read, and gaps, without the ticket name |
| `doubt` | where the planner was unsure between two routes, why, and the text of the request; the planner is told to mask names in it, and the program does not check that it did |
| `return` | the problem lines a gate sent back to the agent |
| `requests` | figures of your free requests |

For a free request, `requests` gives its id, its route, the time and number of hand-outs of its stages, the number of returns, the price in each currency as a lower and an upper figure, and words for what is missing from these figures. Such words say, for example, that usage was unmeasured, that the price is incomplete or that a stage is still open. The section holds no text of your request. With no free request it is an empty list. When the requests cannot be counted it is left out.

### What is cleaned

There are two cleanings.

1. **When a record is written.** In your words, fault notes, doubts and returns, the secrets and mail addresses the program recognises are replaced. Names and paths stay as they are in these records and in those of `paths/`, except in a kind or a gap word too long to keep whole.
2. **When the pack is made.** The texts of the records are cleaned again of the secrets and mail addresses the program recognises. The project folder's path becomes `<project>`. A home folder, another person's under `home` or `Users` too, becomes `<home>`. Your user name, login and the words of your full name become `<user>`, and the name of the project folder becomes `<project>`, within the limits below.

Secrets are found by the shipped patterns and by your own pattern, if project knowledge holds one. A secret that matches none of them stays. A mail address is recognised by its usual form. An address written in another way can stay, whole or in part: for example one with no dot after the `@`, such as `name@intranet`, or one with a name in quotes before the `@`.

Neither cleaning knows the names of other people, firms or products. In a trial, the name of a made-up person and company went into the file as written. A path outside the home and project folders, such as one under `/srv`, stays too. How far a name is replaced depends on its length and on what stands around it. A name of one or two characters written in plain Latin letters and digits is replaced only where it follows a path separator or `~`: for the user `zq`, `/opt/zq/x` changes while `zq/x` and `zq` in a sentence stay. A name of three or four such characters is replaced wherever it stands as a whole word, a path part included, and stays inside a longer word: `anna` stays in `annasmith`. A longer name is replaced inside longer words too, and so is a name of three or four characters that holds any other letter. A name spelled in another way than your system holds it, such as without its accent, can stay. The pack does not warn you about every such case, such as a short project name. A path that reaches your project through a link is not recognised as the project's.

The words of the program's own lists, such as kinds and stage names, are kept as they are. A text that cannot be cleaned is replaced whole by `<secret>`. The file is not encrypted: read it before you send it.

### What it prints

A first line counts what was packed, for example "Packed: 2 findings, 3 words, 2 paths, 1 doubt, 3 returns." Then come, as they apply:

- "Requests: 3, with the route, stage times, returns and price of each", with a count of those not measured whole; or "Requests: not counted" with the cause.
- A line saying that prices use the package's rates alone, when your correction file cannot be read.
- "Left out: `collect/<name>` (`<reason>`)" for a file or folder it did not take, such as a file unknown to the pack, one whose name is not a record's, or one that cannot be read. After twenty such lines, the rest are counted.
- One line about the repository: no collect file is in it; or some are, and nothing there was changed; or git could not be asked, which is the case in a folder that is no git repository.
- Words files that the repository holds are named and kept out of the pack, since they may be another person's. Other records that the repository holds, such as fault notes, are packed, even if another person made them.
- A warning when the `.gitignore` of the folder holds something other than the one line `*`.
- A warning when your user name could not be read, or is too short to mask everywhere.
- The path of the file, then "Nothing was sent: read the file, then send it yourself if you wish."

### When it refuses

- A link or a file stands in place of `collect/`: "collect/ is a link or not a folder".
- `project.txt` holds something else than a project number: "collect/project.txt holds no project number: delete that file and run factory collect pack again; a new number is made".

A record it cannot read does not stop the pack. It is named in a "Left out" line.

## The chat command qa-collect

`factory host_adapter register --print --command qa-collect` prints the text that sets up the command and the instructions it carries. Installing that text is covered in [install.md](install.md).

The text tells the agent to:

- act when you ask, not on its own;
- ask you, in one message, what went wrong and what the factory should do differently, unless your call already says it;
- record your reply with the words command, and a fault note for a fault you name;
- run the pack, read the file, tell you what is in it, and offer replacements for names of firms, products and people;
- change the file on your yes;
- if collect files are in your repository, tell you, and take them out on your word;
- end with the path of the file and say that nothing was sent;
- if the program cannot run, write a smaller file by hand, leave out passwords, keys, addresses, user names and folder paths, and tell you that no program cleaned it.

These are instructions to the agent. The program does not check that they were followed.

## What a free request leaves here by itself

A free request writes some records with no collect command from you. See [free-request.md](free-request.md) for the request itself.

| File | When it is written |
|---|---|
| `paths/<time>-<n>.json` | when a request that did work is finished, the onboarding included, if it has steps to list; an `answer` route leaves none, and neither does a request that was stopped |
| `doubt/<time>-<n>.json` | after the gate has checked the plan, when the planner said it was unsure between two routes |
| `return/<time>-<n>.json` | when a gate sends a stage back with problems |

A return keeps the gate's problem lines, which can quote names from the plan, such as a target's name, and paths of the request record. In a doubt, masking names of people and companies in the request text is left to the planner, as its brief tells it to. The program itself masks the secrets and mail addresses it recognises there.

The briefs also tell the agent to record a fault of the factory it meets as a fault note.

The [dashboard](dashboard.md) shows the fault notes.

## What you decide

- **What you say.** You choose whether to give words at all. The chat text tells the agent that you may skip either question.
- **What goes out.** The pack file is plain JSON. You may change text between quotes or delete whole rows before you send it, as the note inside it says.
- **Whether to send it.** The program sends nothing.
- **What to do with files already in your repository.** The pack reports them and leaves the repository as it was.

The collect commands do not stop to ask you a question. The questions described above are asked by the agent.

## The files under `.light-factory/`

All paths here are below `.light-factory/collect/`.

| Path | What is in it |
|---|---|
| `words/`, `findings/` | what the two commands above write |
| `paths/`, `doubt/`, `return/` | what free requests leave |
| `pack/` | the files made by the pack |
| `project.txt` | a random code, made at the first pack, that stands for this project in the files |
| `.gitignore` | the one line `*` |

The program writes `.gitignore` when it records something there and finds none, or finds an empty one. A `.gitignore` with other text is left as it is. With the line `*`, git leaves out the files of the folder that it does not already track. A project with no git has no such effect, and another version control system does not read this file.

## What it does not do and does not guard

- It sends nothing, and it does not encrypt the file.
- It does not judge whether your words or a note are right. It checks form: size, encoding and known secret patterns.
- It does not recognise names of other people, firms or products, secrets that match no pattern, or mail addresses of an unusual form.
- It does not mask names or paths in the texts of the records under `collect/`; the second cleaning is applied to the pack file.
- It does not take out of your repository what was already added to it.
- It does not delete old records or old pack files. A new pack gathers the records that stand in the folders again.
- Its price figures can be incomplete or unmeasured, as the words beside them say.
