# Two commands a worker can ask before a push (retro sweep, F4 and F8)

Node N4 of `forge/specs/20261228-retro-sweep-decisions.md`. One builder. Both commands are asked by hand; neither is a gate, a hook or a CI row, so neither adds a duty that code holds.

## 1. `universality.py text`: is there Cyrillic in a text that leaves the repository

Why: a commit message and the text of a pull request are English by CLAUDE.md, and no code reads them. Sessions searched by hand; `grep -P` with a code point fails where no UTF-8 locale is set and prints nothing, which looks like a pass. Measured on 28.12.2026: 2 of 32,928 message lines since 01.12 hold Cyrillic, so a command is enough and no gate is built.

Form: `universality.py text [--root D] [--range A..B] [FILE ... | -]`.

- Sources: each FILE; `-` is standard input; `--range` gives the message of each commit of `git log A..B` (subject and body). At least one source is given, otherwise exit 2 with one line of use. `--range` and files together are both read. `--range` takes `A..B` only: one revision is refused with exit 2, for git would read its whole history and not the commits after it.
- The class is `CYRILLIC` of this module, the one that judges `factory/`; no second pattern.
- Output: one line a hit, `<source>:<line>: <the letters found, as U+XXXX, at most five>`, where the source is the path, `stdin` or the first ten characters of the commit id; then `text: <n> lines read, <m> with Cyrillic`. The output is ASCII, so that no console code page can break it. The line count shows that something was read.
- Exit 0: read, none found. 1: found. 2: cannot judge: a file is absent or is not UTF-8, standard input is not UTF-8, git fails or the range holds an unknown revision.
- Empty input: `text: 0 lines read, 0 with Cyrillic`, exit 2: nothing was judged, and a pipe whose first command failed looks exactly like this. An empty range is exit 2 too, for the same reason. A UTF-8 byte order mark is accepted.
- Standard input and git's output are read as bytes and decoded as UTF-8, never by the console's code page. PowerShell 5.1 pipes in another encoding: such text is "not UTF-8" or comes with question marks in place of letters; the second cannot be seen, so the help line says to give a file there.

The scan without the word `text` first stays as it is, byte for byte in its output.

## 2. `go_checks.py cyclomatic`: functions over the limit, with no test run

Why: the limit of 15 (`go_cyclomatic` of `forge/budgets.json`) is judged inside `go_checks.py crap`, which runs the whole Go test set first; that belongs on CI. So a builder learned of a too complex function from a red CI run. The number needs only the parse.

- `forge/tools/go_metrics/main.go`: a flag `-cyclomatic`. With it `-profile` is not needed and is refused when given (exit 2); each source file that the present run judges is parsed, and each function over the limit gives the present line `<file>::<name> cyclomatic N > M...`, by the same code that prints it today: one function builds that line for both roads. The head line is `go-cyclomatic: <n> findings; <k> functions`. Exit 0, 1, 2 as today; no function read is exit 2.
- `forge/tools/go_checks.py`: the check `cyclomatic` builds the helper by `build_metrics` and runs it over `factory` and over `forge/tools/go_metrics`, as `metrics` does with the full run, and prints both reports in the form of the other checks. Before that it runs the positive control: the same binary on the fixture folder of `control`, or, where that folder holds no function over the limit, on a budget whose limit is 0. No finding in the control is exit 2.
- No row in `forge/ci-jobs.json`: `crap` already judges the same number there.

## 3. Error direction

Both commands are advice. An empty or unreadable source must never read as a pass: exit 2. A false hit is not possible for the first (the class is a range of letters) and for the second it equals the gate's.

## 4. Tests, strongest first

1. `text -` with a line of Cyrillic given as UTF-8 bytes under `PYTHONIOENCODING=cp1252`: exit 1 and an ASCII line;
2. `text --range` over a scratch repository with two commits, one of them with Cyrillic in its body only: exit 1 and that commit's id; the other commit alone: exit 0;
3. empty input, an absent file, a file that is not UTF-8, an unknown revision, no source: exit 2 each;
4. a text with Latin letters with accents and with typographic quotes: exit 0;
5. the full run and the new flag name the same functions on the test module of `main_test.go` with a tight limit;
6. `-cyclomatic` with `-profile`; an empty module: exit 2; a function exactly at the limit is not named, one above is.

## 5. Four small texts and one limit (F18, F20, F21, F22 of the decision table)

- **F18.** `dispatch.py`: the Go clause of the builder's duties says to run `go test` with `-count=1` always. `forge/TESTING.md` gets one line where it speaks of the local run: without `-count=1` the go command stats every file a test opened, for the key of its result cache; on this Windows machine two runs of `./tools/free` passed 30 minutes, with it they took 180 to 270 seconds (local Lead, 28.12.2026).
- **F20.** `mutate_once.py`: the limit of one test run is 300 s in place of 90 and 120 (Go's own `-timeout=300s`, the outer limit 330 s, the Python run 330 s), one named constant. It guards against a mutant that never ends, and stays for that. The outcome of a run past the limit stays what it is today.
  The reader of these numbers is `.claude/agents/critic.md`, Mechanical layer and probe: its time for the whole probe goes to 600000 ms in the same merge, for control plus mutant may now take 660 s (build review t-11304CWD).
- **F21.** `journal.py`: `--event return` whose task was prepared for a critic and whose note holds the word `blocker` or `blockers`, not preceded by `no `, `0 ` or `non-` and not followed by `: none` or `: 0`, prints one line: `blocker: the reviewed task gets a reject with its cause; its fix round owes a critic re-review`. It writes and refuses nothing. The word `blocking` does not count.
- **F22.** `dispatch.py`, the requirements print: a question among those a dispatcher asks: a stop, a hold or a state this change sets: what lifts it, who does it, and what then goes on.

Tests: a row each for the printed line of F21 (critic with `blocker`; `no blocker`; a builder's return with the word: nothing), the constant of F20 in the command that the test already pins.
