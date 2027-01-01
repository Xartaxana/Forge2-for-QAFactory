# Install and setup

This page is about putting the program `factory` into your project, updating it, and printing the text that lets you call it from your agent's chat. The overview of the product is [here](../README.md).

## What it is for

The factory comes as a release package: a folder that holds `START.md`, the craft pages, data tables, documents and, under `bin/<os>-<arch>/`, one executable for each system it was built for (`factory.exe` on Windows). Installing copies that folder into your project, after checking it against a digest that you give.

A digest here is one SHA-256, written as 64 hexadecimal digits, computed over the list of the package's files: each file's path and the SHA-256 of its content. It is not the digest of any single file.

Setting up has a second part. The install does not tell your agent host about the factory. A second command prints the text for that, and you or your agent put it in place.

Below, `factory` stands for the path of the executable you run. To install, run the one in the release folder. For the other work, run the installed copy, `.light-factory/factory/bin/<os>-<arch>/factory`.

The commands here end with exit code 0 on success. A refusal goes to the error stream, with exit code 2 when the command was typed wrong and 1 for the other cases.

## Which build you have

`factory version` takes no arguments and writes no file. It prints one line of this form:

```
factory source <64 hex digits, or unknown>
```

The digits stand for the source code the executable was built from. They are not the package digest. A build made without that value prints `unknown`.

With an argument it refuses: `version takes no arguments; use factory version`.

## The digest of a package

`factory install --digest` reads the package that the running executable lies in, which is the folder above its `bin/`, and prints the digest of that package. It writes nothing.

The digest covers the paths and contents of the files in the package. It does not cover file permissions, empty folders or a `.git` folder at the top of the package.

It refuses when the folder lacks `START.md` or `bin/`, or holds a symbolic link or a special file. The refusal reports a package defect, holds the words `package unreadable:` and names the reason.

The digest you approve has to come from a place you trust. A digest computed by the copy you are about to install, and handed straight back to it, proves nothing about where that copy came from.

## Installing and updating

`factory install --project <folder> --trust-sha256 <approved digest>`

The folder has to exist. The digest may be typed in upper or lower case.

The program compares your digest with that of its own package before it writes into the project. Then it copies the package into the working folder `.light-factory/factory.incoming/`, compares the copy, moves it to `.light-factory/factory/`, and writes the receipt `.light-factory/install.json`, which records the digest. Files under `bin/` are made executable.

On success it prints:

```
install: new factory source <digits> at .light-factory/factory
ignore: created
next, for <project folder>:
follow .light-factory/factory/START.md
```

- The first line says `replaced` in place of `new` when a copy was already there.
- `ignore: created` means it wrote `.light-factory/.gitignore`. It does that when the project had no installed copy and a `.git` is found in the project folder or above it.
- `ignore: kept` means a `.gitignore` was already there, and it was left as it was.
- `ignore: absent` means there is none and none was written.

**What the written `.gitignore` leaves out:** the installed copy, the install's working folders, the receipt, `request.md`, `reply.md` and the stop flag. Other files under `.light-factory/` are not listed in it. The folders `collect/` and `dashboard/` get a `.gitignore` of their own, with the line `*`, when the program makes them. Git can see the rest, unless your own ignore rules leave it out.

**An update** is the same command, run from the newer release with the digest of that release. The installed copy is replaced, and the old copy is not kept after a successful install. In the folder `.light-factory/` it rewrites the copy and the receipt and leaves your project's records beside them. After an update, print the chat command again (below) and replace what you placed before: the program does not change those files.

Update when no step is running; a request between two steps goes on with the new version. The result of a step that was handed out before the update is taken by the new version's rules, so the step can be returned once for something only the new version asks for.

**The emergency stop** (`factory stop`) does not hold an install back. The line that says the factory is stopped is printed, and the install goes on.

### What an install refuses

| What happened | What it says |
|---|---|
| An option is missing or misplaced, or the digest is not 64 hex digits | `name --digest, or --project and --trust-sha256 with a 64-digit hex digest`, then the command's form |
| An option is unknown, or one that takes a value has none after it | the problem, then the form |
| An option is given twice | `use each option once`, then the form |
| Your digest is not that of the package | `package digest differs from the approved digest; use the independently verified release copy` |
| The package changed while it was copied | `package changed during copy; retry from the approved release` |
| The release folder is inside the project's `.light-factory`, or the other way round | `use a release copy outside the project's work root` |
| `.light-factory` is a symbolic link | `.light-factory: symbolic links and special files are refused` |
| `.light-factory` is a file | `.light-factory must be a real project directory` |
| `.light-factory/factory` is a file | a line ending `is not a package directory; move it aside` |
| `.light-factory/factory.incoming` is there | `factory.incoming exists; after confirming no installer is active, rerun with --after-cut` |

A project folder that does not exist is refused with the system's own message about the path.

When `.light-factory` is a file, Windows prints the refusal alone; on other systems the line saying the factory is stopped can be printed ahead of it, though you set no stop.

### After an interrupted install

While it works, the install keeps a folder `.light-factory/factory.incoming/`. It serves as a lock: a second install is refused while the folder is there. A cut install can leave it behind. So can a finished update on Windows, when a program of the old copy still runs or has only just ended: the line begins `the new copy is installed`, the exit code is 1, and only the old copy is left to remove, by the same flag as below.

First make sure that no other install is running. Then run the same command with the flag added: `factory install --project <folder> --trust-sha256 <approved digest> --after-cut`. The flag removes the leftover folder, including an old copy kept inside it, and installs again. If a program in that folder still runs, the line says that the folder could not be removed and that nothing was installed by this run: end that program and repeat the same command.

If the folder holds something the install does not put there, it refuses: `incoming directory contains unrelated files; move it aside manually`.

A cut or failed install can also leave no receipt. Then the installed copy's commands, other than `version`, `install` and `stop`, refuse with `no valid installation receipt in .light-factory (...)` and name the install command to run. A failure of the swap, or of writing the new receipt, is reported in a line that says what to do next. If the old receipt cannot be removed, the line begins `remove the old receipt:`, gives the cause and tells you to clear it and run the install again.

## Setting up the chat command

The package has three chat commands:

- `qa-factory` takes your request.
- `qa-collect` gathers what the factory recorded about itself into a file that you may send to its developers. Its page is `collect.md`.
- `qa-story` starts a [story](story.md): a story, a task or a feature tested as a whole, on a longer and dearer route than `qa-factory`. No other chat command starts one; in the terminal, `factory free start --request-file <file> --flow story` does.

The commands below run from your project folder or a folder inside it, with the installed copy.

### Which hosts are known

`factory host_adapter list` prints one line for each profile shipped with the package: its id, then the host's name. The ids are:

<!-- generated: profiles -->
```text
claude-code
codex
```
<!-- /generated -->

It writes nothing.

### Printing the text

`factory host_adapter register --print` prints the text for the first command. It writes nothing: the program puts no file in place.

The flags follow `--print`:

- `--profile <id>` picks a host profile, such as `codex`.
- `--command <name>` picks the chat command: `factory host_adapter register --print --command qa-collect`.
- `--name <name>` gives the chosen command another name. Do not give two chat commands the same name: they would take the same file.

A value is made of lowercase letters, digits and `-`, does not start with `-`, and has at most 64 characters.

The output holds, in order:

- `entry place:`, the instructions file of your host;
- the entry line, a paragraph to add to that file;
- `command place:`, where the command file goes;
- `command call:`, what you type in chat;
- `command form:`, which says whether the host has its own form or gets the default;
- the command file itself, between the lines `>>> command file` and `<<< command file`.

The command file names the executable for the system you ran the command on. Print it on the system where the agent will run it.

### The two shipped profiles and other hosts

| Profile | Entry place | Command form |
|---|---|---|
| `claude-code` | `CLAUDE.md` | a skill file, `.claude/skills/<name>/SKILL.md`, called `/<name>` |
| `codex` | `AGENTS.md` | the default form |
| no profile fits | the instructions file your harness reads at its start | the default form |

In the default form the command file goes to `.light-factory/<name>.md`. You call a command that takes a request in plain words, `qa-factory: <request>` or `qa-story: <request>`, and `qa-collect` by its name alone. The `.gitignore` written by the install does not leave this file out.

### How a profile is chosen

With `--profile`, that one is used. Without it, the environment variable `FACTORY_HOST_PROFILE` names it if set. Otherwise the program looks for the session variable of each shipped profile: `CLAUDE_CODE_SESSION_ID` for Claude Code, `CODEX_THREAD_ID` for Codex. If neither is set, you get the default form.

### What this command refuses

- Both session variables set and no choice made: `the profiles claude-code, codex fit this session; set FACTORY_HOST_PROFILE to the one this session runs in`.
- A profile that does not exist: `profile <id> is not shipped; factory host_adapter list names the shipped ones`.
- A `FACTORY_HOST_PROFILE` that cannot be a profile name: `FACTORY_HOST_PROFILE is not a profile id; set it to one that factory host_adapter list prints`.
- A chat command that does not exist: `no command <name> in this package; it has: qa-factory, qa-collect, qa-story`.
- A mistyped argument list: the problem, then the form of `factory host_adapter`.
- The old words `probe` and `grant`: one line saying what to do in their place.

Both `list` and `register` also refuse in these cases:

- You are not inside a project with a `.light-factory` folder: `no root: walked ... run inside the project or install with factory install --project <folder>`.
- You run a copy other than the installed one: the line reads "run the installed factory copy".
- There is no valid receipt: `no valid installation receipt in .light-factory (...)`.
- The emergency stop is set: the line says that the factory is stopped and that you can lift it with `factory stop --lift`.
- The text to print matches a secret pattern, shipped or your own: `secret detected: mask the value before recording it`.

## Removing the factory

No command does this. Delete by hand:

- the folder `.light-factory/` of your project. The answers and evidence saved in the records of your requests go with it, and so do bug reports for which nobody named another place; [the overview](../README.md#what-it-stores-in-your-project-and-where) says what else it holds;
- each command file placed outside that folder, such as `.claude/skills/<name>/SKILL.md` for Claude Code;
- each entry line added to the instructions file of your host; it ends with `(light-factory entry)`.

What your requests made elsewhere in the project, such as tests, stays.

## What you decide

These commands print and refuse; they do not wait for an answer. The choices are yours:

- **Which digest to trust.** It is what the install checks the package against.
- **Whether to use `--after-cut`** after an interrupted install, or to move a folder aside when a refusal asks for it.
- **Where the printed text goes.** You place the entry line and the command file, or ask your agent to.
- **Which profile and name** the chat command gets.

## The files it keeps

Paths are relative to the project folder.

| Path | What it is |
|---|---|
| `.light-factory/factory/` | the installed copy of the package |
| `.light-factory/install.json` | the receipt: the digest the install checked |
| `.light-factory/.gitignore` | written under the conditions above |
| `.light-factory/factory.incoming/` | present while an install works, or left by a cut one or by an update that could not remove the old copy |

`factory host_adapter` adds no file to this list.

## What it does not do and does not guard

- It checks no signature and downloads nothing. The trust rests on the digest you give.
- The digest is checked at install. Afterwards, the installed copy's commands, other than `version`, `install` and `stop`, read the receipt and check where the running copy stands, but they do not compare the installed files with the digest again. A changed file there does not by itself stop a command. `factory install --digest` run with the installed copy prints the current digest, but the program doing the sum is the one being checked.
- It does not edit your host's instructions file or command files, and does not check that the text was placed or is current.
- It does not start an agent or try the host out. A printed profile is no proof that your host reads the files as described.
- It has no command to uninstall; [what to delete](#removing-the-factory) is above.
- An install does not look for unfinished requests before it replaces the copy.
