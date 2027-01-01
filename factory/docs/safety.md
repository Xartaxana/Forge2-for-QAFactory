# Safety and stop

This page is about two protections of the program `factory`, the emergency stop and the check for secrets in text, and about what neither of them guards. The overview of the product is [here](../README.md).

## What it is for

You may want the factory to halt in a project: something looks wrong, or you want to look before more is done. `factory stop` does that with a flag file, and `factory stop --lift` removes the flag.

You may also paste a key or a token into your words by mistake. The program compares some of the text that passes through it with a list of secret patterns. It refuses some text, masks some, and keeps some exactly as you gave it. The table below says which is which.

The program acts only through its own commands. Besides the files handed to them, they read the factory's records, what git says has changed and the content of those changed files, the names of files below your project root when an agent asks for a permission to write, whether a place named as a source exists and, for the dashboard and the pack, the session files of your agent application. The program does not watch or hold back what an agent does with other tools.

## Stopping the factory

Run these from the project folder or a folder below it. The program looks upward from where you are for the folder `.light-factory`.

### Set the stop: `factory stop`

It writes `.light-factory/stopped.json` with the time and the name of your account, and prints:

```text
The factory is stopped in this project. A stage already at work is not interrupted, but its next factory command is refused and tells it to end its turn; stop it in your harness. To let the factory work again: factory stop --lift
```

If a stop already stands, it changes nothing, so the first time and name are kept. It then prints the line that refused commands print (below). It does not need the installed data files, the install receipt or the project knowledge to be readable.

If the flag cannot be written and nothing stands under its name, the command fails and says that the factory is not stopped. It tells you to make a file or a folder of that name by hand, which stops the factory.

### While the stop stands

These commands still run:

- `factory version`
- `factory install`, including an install into the stopped project, which prints the stop line, installs and leaves the flag in place
- `factory stop` and `factory stop --lift`
- `factory free status`, with or without `--task`; it prints the stop line and says not to start or go on with the steps it names until you lift the stop
- `factory journal tickets`
- `factory record load`

The other commands of the program's usage list are refused, among them `factory free next`, `factory knowledge list` and `factory dashboard page`. A command typed wrongly gets its usage message first. A refused command prints one line and ends with exit code 1:

```text
The factory is stopped in this project (by "<account>", <time>). Its commands are refused until the person lifts the stop: factory stop --lift (factory is the program under .light-factory/factory/bin/). Still answering: factory free status lists the unfinished requests with their ids, factory free status --task <id> shows one, factory journal tickets lists the tickets. If you are an agent: show the person this line, end your turn, and never lift the stop yourself.
```

### A stage already at work

The stop does not interrupt an agent that is working. The program looks for the flag when a command begins, so the agent meets the stop at its next `factory` call that is not in the list above. To halt the agent at once, stop it in the application that runs it.

### Lift the stop: `factory stop --lift`

It removes the flag and prints that the factory works again, and that `factory free status` lists the unfinished requests. With no stop set it prints `No stop stands in this project.`

Anything found under the flag's name counts as a stop: a file with other content, an empty folder or a link. If the content cannot be read, the line says `who and when: not readable`. The lift removes a file, a link itself or an empty folder. A folder with files in it is left alone: the command fails, says the stop still stands and asks you to move the folder away. If the flag cannot be removed for another reason, it says so and asks you to free it or remove it by hand.

The program does not check who runs the lift. The stop line tells an agent never to lift it, and that is an instruction in text.

### Wrong use

`factory stop` takes no argument, and `--lift` is its one flag. Anything else gets `stop takes nothing, or --lift; use factory stop [--lift]` and exit code 2. Outside a project the command fails with `no root: walked ...` and names how to install.

## The secret check

The shipped patterns are in `.light-factory/factory/data/secret-patterns.yaml`; a few more are built into the program. Between them they look for things such as private key blocks, values assigned to a name such as a password or an API key, tokens with the known beginnings of several providers, web tokens, bearer and credential header lines, and a password inside a web address. A value that is only a variable reference such as `${NAME}` is let through after most names, for example `password=${NAME}`. The name of the AWS variable that holds a secret access key is itself a match, whatever stands after it, and a run of 40 or more letters, digits, `/` and `+` that follows it closely is a match too, and so is a web address with a reference in the place of its password.

Text written with percent or backslash escapes is decoded before it is compared. Other encodings are not: a token written in base64 passes unless something else in the text matches. A pattern finds what it describes and nothing more.

The shipped table also lists file names, such as `.env`. These rows do not refuse or mask anything in the program.

### What is refused, masked or kept

The main cases are these.

| Text | What the program does | You see |
|---|---|---|
| the request file of `factory free start` | refuses before the request is written | `free: the request: secret detected: mask the value before recording it`, and what to do |
| a row given to `factory knowledge add` or `set` | refuses | `secret detected: mask the value before recording it` |
| the file of `factory collect words` or `finding` | stores it with the matches and recognised mail addresses masked | a line saying a secret or a mail address was removed |
| your words or a checker's reply, passed with `--file` to `factory free said` or `factory free resume` | refuses before anything is recorded | `free: the reply: secret detected: mask the value before recording it`, and what to do |
| questions and replies printed by `factory free next` and `status` | prints them masked | `<secret>` in place of the value |
| a question a stage asks with `factory free ask` | stores it as given | masked when printed |

A question a stage asks stays as given in the request's `questions/` folder and in the instruction files (briefs). Refused words stay in the file you gave, such as `.light-factory/reply.md`, until you change it. Replies recorded by an earlier version of the program stay as they were given. Files that agents write are not cleaned either. If a real secret got into one of these files, remove it there and change the secret.

### Your own patterns

You can add a project pattern, written in the RE2 form of regular expressions. The program takes it from your answer to a question: a stage asks, you reply, and then this records it:

`factory knowledge set secret_patterns --value <RE2 pattern> --source answer:<request>/<n>`

Here `<request>` is the id of a request and `<n>` the number of an answered question in it.

- It is added to the shipped patterns. It does not replace them.
- A source that does not name an answered question is refused. The program cannot see who wrote the reply.
- A pattern that does not compile, or that matches empty text, is refused.
- The command takes one value; to cover several shapes, join them with `|` in one pattern.
- Once recorded, the command line cannot replace it, and ends it only by the row's number and on an answer you gave in a request that has not ended (see [project knowledge](knowledge.md)); otherwise the refusal says that a new answer of yours is needed, given in a request.

If `.light-factory/knowledge.yaml` cannot be read, the program falls back to the shipped patterns and warns that your own are not masked; `factory free status`, for example, still runs. If a stored pattern is broken, for example after a hand edit, commands that open the project's records are refused; the refusal tells you to move `knowledge.yaml` aside and record what you need again. `factory stop` and `factory version` still run. Moving the file aside also removes the mark that the project is onboarded, so the next ordinary request is refused until it is onboarded again.

## What you decide and where the program asks you

The stop is yours to set and lift; the program asks nothing about it. Two other points protect your repository, and in the default mode the program stops for your answer at both. [The free request](free-request.md) describes these stops.

**Permission to write.** The text tells the agent to ask before it changes test files or your project's documents where you have not allowed it. It asks with `factory free ask` and `--ban write`, and you answer `allow` or `deny`. Your answer is kept in `.light-factory/opened.jsonl`; to take back an `allow`, delete the matching lines there.

**Changed files.** At the last step of a request the program asks git which files changed since it began, and for those that no permission or plan covers, and for every one in a place where you answered `deny`, it asks you `keep` or `undo`. It undoes nothing itself, and without git it records that this was not checked.

**What you forbade for good.** When you refuse an act, a place or an access in an answer, the text tells the agent to keep it in project knowledge at once, and every later step is told not to do it and not to ask again, unless a request itself asks for it, or needs a look at production that you left to your word. Work that needs it is left undone and named. When you lift it for good in an answer, or take back a yes you gave for good, that too is kept at once, and the request's prints show it. The program cannot stop an agent that does it all the same: only the rights of your environment can. A known limit: the program does not read a no about files that you gave in words. If an agent breaks such a no in a place its own plan names for results, you are not asked about the file; it stands among the results. Your answer `deny` to a question about changing files has no such gap on the branch or branches the question named. Not kept for later requests: a no in the text of a request itself, or one given after the request has ended.

**Production.** The text of every step tells the agent that it never changes anything on production, the stand your real users work on, and that no word in the chat opens that: it sends no form there, registers nobody, signs in only with an account you gave for it, and sends no load. Looking, with nothing changed, it does only when you ask for it by the stand's name, in a request or in an answer; what you allowed for good is not asked again. An act that may change something is left undone and named. The agent takes a stand for production when you or your project call it that, or when its address is given to real users. When your request needs such a stand and does not call it production itself, the agent asks you once whether it is production and whether it may look; if you say it is not production, it may test there, in later requests too. When your request calls it production and needs a look you did not ask for, the agent asks only whether it may look. A ticket or a page that says so does not count. Where nobody is asked and you gave no word to look, the stand is left alone and what stayed undone is named. The program does not recognise production and blocks nothing: the agent can miss a production stand that nothing in the project marks. Only the rights of your environment hold it for certain.

**A refused act.** When you or your harness refuses to let an agent delete, send or change something, the text tells every step not to do it another way until you allow it, unless only the command's form was refused or the refusal names the way. The step writes down what was refused and stays undone. The program neither asks about this nor checks it.

## The files it keeps under `.light-factory/`

| File | What it holds |
|---|---|
| `stopped.json` | the stop flag: time and account name |
| `opened.jsonl` | your `allow` and `deny` answers, with the pattern and branch |
| `knowledge.yaml` | project knowledge, your secret pattern included |
| `reply.md` | your last reply, on its way to the program |

At a first install inside a git repository the program writes `.light-factory/.gitignore`, if none is there. It leaves out the installed program, the install receipt, `request.md`, `reply.md` and the stop flag. That file does not leave out the request folders under `free/`, which hold your request, your replies and whatever an agent left in a `tmp/` there, so look at them before you commit the `.light-factory` folder.

## What it does not do and does not guard

- The stop does not end a running agent or any program the agent started.
- It does not stop an agent from reading, writing or running things with tools other than `factory`.
- Anyone who can run the command or delete the flag file can lift the stop.
- The program installs no hook in your agent application. Permission to write is something the agent is told; no write is blocked while it happens.
- The changed-files question looks after the fact. It does not see files that git ignores or files outside the repository.
- The secret check covers only part of the text handed to the program's commands, as the table above shows. It does not clean your repository, the agent's chat or the files agents write.
- A secret that no pattern describes, or one in an encoding the program does not decode, passes.
