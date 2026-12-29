# The part `other-vendor`: a second critic by Codex

A release may leave this part out; the forge works without it. It gives a command,
`forge/tools/other_vendor.py`, that runs a critic of another vendor, Codex, on one commit and writes its verdict into
`forge/specs/reviews/`. The Codex session is given tools that read the reviewed files. The skill `other-vendor` says when a review is owed and
how its findings are marked.

## What it costs

Measured in the forge's own repository, on a 36,000-byte plan and on a 230-line
diff: about 3 minutes, 5 to 7 points of one five-hour window, under 1 point of the weekly one.

## What leaves your computer

Your request, the critic's rules, `CLAUDE.md` where the project has one, each part of a file that the critic opens, and the file
names and lines that its searches find go to the service of Codex's vendor. The home holds the session's record and a log of
its calls; with `--out <folder>` a copy of that log goes into that folder. Keep the home and that folder out of git.

## Prepare the machine

1. Codex `codex-cli 0.179.0`: the adapter, `forge/tools/codex_arm.py`, refuses any other. To see yours, run Codex with
   `--version`.
2. A new, empty folder as Codex's home, used for nothing else. Sign in with Codex's own login with `CODEX_HOME` set to
   that folder. The folder holds no settings: no `config.toml`, or one with no key. A file the adapter does not know
   there is refused.

## Check both before a review

Set `CODEX` to the full path of the program and `CODEX_HOME_DIR` to the home. In `bash`, in your project's folder:

```sh
python -B forge/tools/codex_arm.py version --exe "$CODEX" --home "$CODEX_HOME_DIR"
python -B -c "import sys; sys.path.insert(0, 'forge/tools'); import codex_arm; print(codex_arm.home_why(sys.argv[1]))" "$CODEX_HOME_DIR"
```

The first checks the program, not the home: it prints one line, or nothing with exit 13. It needs `claude` on your
`PATH`. The second prints `None`, or what in the home is refused; for a folder that does not exist it prints `None` too.
Neither checks that you are signed in.

## Run one review

Set `TASK_FILE` to the path of a text file with your request to the critic; the text holds the spec's path. Set `SCRATCH`
to the path of a folder that is empty or absent, outside the project and the home. The commit holds the spec and
`.claude/agents/critic.md`.

```sh
python -B forge/tools/other_vendor.py --commit HEAD --spec forge/specs/your-spec.md --task "$TASK_FILE" --slug your-step --scratch "$SCRATCH" --exe "$CODEX" --home "$CODEX_HOME_DIR"
```

The model comes from `.codex/agents/critic.toml`; `--model` names another. `--input` adds a file. The critic gets each
file as the commit holds it, whatever `.gitattributes` says; a symbolic link is a file with the link's text, and a submodule an
empty folder.

## What a refusal means

- Exit 2: an argument or the project's setting is refused.
- Exit 3: the tree for the critic could not be built.
- After exit 2 or 3 no session ran.
- Exit 4: the session failed; the line names the adapter's exit. For example 12 is the home, 13 the version, 23 a
  spent limit. After a limit, or two failures of Codex in a row, `paused.json` in the home stops later sessions;
  one with an `unknown` reset stays until you remove it.
- Exit 5: the session ran, its verdict was not written; the answer is kept in the scratch folder.

## Without Codex

In `forge/project/project.json` set `"other_vendor_adapter": null`. The command then says so and exits 2.
