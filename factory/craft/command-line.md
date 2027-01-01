# Command-line programs: check what a person and a script each get back

## Outcome

A changed command is checked as a person and as a script meet it: its exit code, standard output and error stream read apart, its behaviour on bad input, with nobody at the keyboard, when stopped halfway, and the files it leaves. Old calls others depend on work, or each break is named. Each result names the build, system, shell, and terminal or pipe. What could not be run is said as not measured, with why.

## Craft

### What this page covers and where its neighbours begin

- This page holds a command's arguments, help, codes, streams, pipes, files, interruption, settings, prompts, output encoding and language, and secrets passed as arguments.
- A program that keeps running goes by `background-processes`, and which systems are supported by `compatibility`. Two runs at the same moment go by `concurrency`. Choose values as `test-design` says; keep and clean up data as `test-data` says.
- Not covered here: full-screen terminal programs, shell completion, installers; handle them by your own craft and report them under their own name.
- Forms and tools named here are defaults and examples: the person's word first, then the project's practice found by you, then this page. A found practice never widens your rights, and it is asked about, with the reason, only where it contradicts testing logic. Without a tool named here the check is still done, by the project's own means or by hand; what no means reaches is said.
- A story that does not touch a command-line program gets one line, "not applicable: <why>", and no more work.

### Before you check

- Take the expected result from the requirement, then the project's help, README and documented codes and formats, then the scripts and jobs that call the program. A departure from a public convention is a question, its source named; lost data or a secret on screen is a finding by the `bug` page. Conventions on this page come from POSIX, the Command Line Interface Guidelines and no-color.org.
- Find which program runs: print its full path and version.
- Make a fresh scratch folder, and set home, configuration, language and colour variables on purpose. List it with sizes and times before and after each write.
- Record each run's exact command, shell, both streams, exit code, and terminal or pipe. Give every run a time limit, so a hang is a result.
- A quick look is the help and version, the new behaviour once and one bad input once, with read-only commands. Read about an unknown destructive command before running even its help.
- The faults below are a start, never a list: another kind is tried, judged and reported the same way.

### A failure that reports success

- A person reads an error; a script sees code 0 and goes on. Zero means success only, and the main failures have their documented codes.
- Make it happen one at a time: an unknown option, a mistyped subcommand, a missing value, a wrong type, two options that exclude each other, a repeated option, a missing file, a folder where a file is expected, no permission. A repeated or conflicting option has no universal answer: read the project's documents, else ask. Expect a message naming the problem and the fix, no raw stack trace, a non-zero code and nothing changed. One failing file among several: a non-zero code and the file named; whether the others are done or all are left is the project's rule, else a question.
- Try each changed option short and long, as `--name value` and `--name=value`, and in another order. After `--`, a value that starts with `-` must be taken as a value. Try a shortened long name: where a library accepts it, a new option can break a caller.
- Exit code tables differ. A POSIX shell gives 127 for a command not found, 126 for one it cannot execute and above 128 for one ended by a signal; a test harness may report a signal as a negative number instead.
- What hides it: the code of the last command in a pipe or a wrapper script taken for the program's, and a test that reads only the text. Control: a call known to fail gives a non-zero code through the same wrapper.

### Output a script cannot read

- A script gets warnings or colour codes in its data. Data and machine-readable output belong on standard output; errors, progress and logs on the error stream.
- Redirect standard output to a file and read the file: it holds data and nothing else. Parse the machine format with a real parser for zero, one and many results, and for values with a space, a quote, a line break or a letter with an accent (U+00E9).
- Pipe the output and look for colour codes, spinners, pagers and prompts. Turn colour off each documented way too: the `NO_COLOR` variable set and non-empty (also try it empty), a dumb terminal type, a no-colour option.
- Run `tool list | head -n 1` with enough output to outlast the reader: it must end without a trace such as Python's broken-pipe error.
- Judge non-English text by the output file's bytes, not the screen. Set the language variables on purpose (`LC_ALL` overrides the other `LC_` variables and `LANG`), and feed input with both kinds of line ending. On Windows a checkout may turn line endings into CRLF and change expected-output files.
- What hides it: a harness that merges the two streams (Bats `run` does unless told to keep them apart), and a screen that shows both as one. Control: an error run puts its message into your captured error stream; one stray line added to a copy of the output makes your parser fail; before saying a pipe gets no colour, see the colour codes once on a real terminal by the same capture.

### It waits for someone who is not there

- The screen freezes, or a job runs until killed. A prompt is right only when standard input is a terminal.
- Run with no terminal: input closed or empty (`</dev/null`), piped, redirected from a file, large, binary, with no final line break. Without a terminal, or with the option that forbids prompts, a command that needs an answer fails and names the option to pass. Every prompted value can be given by option.
- At a terminal, a command that expects a pipe shows help or a message and does not hang.
- A password is not echoed and is not accepted as a plain option value: arguments can be read from the process list and the shell history. Test with an invented one.
- What hides it: your own terminal, where you answer by habit, and a harness that always closes input. Control: a command known to read input, given a pipe you leave open, ends at your time limit and is reported as a hang.

### The wrong setting or the wrong file wins

- It works for you and not in the pipeline: another configuration or folder was read.
- Give one setting a different value at each level and see which wins. A common order is option, environment variable, project file, user file, system file; the project's own order rules. Set the user level through the home folder you made in scratch; the system file only in a throwaway container or by the person's word, else not measured. Try the setting absent, empty and malformed.
- Run from another working directory, with a relative path, a path with spaces and with letters outside ASCII. Each failure names the path.
- Quoting belongs to the shell and the runtime as much as to the program: PowerShell parses arguments again before a native program gets them, and Windows C programs have their own quote and backslash rules. Run in each shell and system the project claims, else mark it not measured.
- What hides it: your own home folder and variables, which a new machine lacks. Control: remove the winning level and see the next one take effect in the same output. If nothing changes, find which value was read before you judge: yours may not have arrived, or the program ignores that level.

### It stops halfway, or runs twice

- Ctrl-C leaves half a file or a lock, or a second run fails or doubles the work.
- Interrupt the command while it works. It exits soon and says something; no target file is cut short (a write by temporary file and rename keeps the old or the new one); then run it again. One interrupt speaks for its moment only, so try early and late, and start again with the leftovers in place.
- Run the same command twice and compare the folder. A dry run changes nothing and names what it would change; it is under test too, so not on real data first. A file touched that was not passed as an argument is a question.
- What hides it: an interrupt that arrives after the work ended, and a check of the screen instead of the folder. Control: the message or the exit code shows the signal arrived while work was in progress, and your before-and-after listing reports a file you changed on purpose. Else not measured.

### An old call stops working

- After the upgrade a saved command or a job fails, or does something else.
- Options, subcommands, configuration keys, environment variables, exit codes and machine formats are interfaces. Rerun the old calls found in documents, pipeline jobs and the project's scripts on the new build, and compare code, field names, field order and files with the previous version. Read each first; run it on scratch data; one that would delete, overwrite or send outside it, deploy, or reach a real account or service waits for the word. Removing or renaming one needs a warning first; added text may break a parser.
- A format meant for scripts ignores the user's configuration and colour settings. Check that the help of the program and of each changed subcommand lists the new option with its real default.
- What hides it: expected-output files regenerated from today's output (trycmd and testscript can both rewrite them), which then prove only that the output equals itself. Review each new line against the requirement. Control: run the old call on the old build and see your comparison pass; change one expected field on purpose and see it fail.

### Proving the check can see the fault

- A clean answer counts only after the same means, used the same way, has shown this kind of fault where it is known to be: the positive control the `manual-pass` page asks of a claim that nothing changed or leaked. Where no such control can be made, the answer is not measured, and why.
- Each fault above ends with its control. In automated checks, run the built program as a separate process with a list of arguments, not one shell string, and set its environment, folder and time limit. A runner that calls the program inside the test process is not proof that the installed command starts. In Bats, a pipe written after `run` reads the output of `run`, not of the program, so the check can always pass; a bare `! cmd` fails the test only on its last line.
- Make each kind of assertion fail once (wrong code, wrong line, wrong stream), then restore.

### What waits for the person's word

- These wait for the person's word, for the stand they name: a command that deletes, overwrites or sends outside a scratch folder; publishing, deploying or pushing; a call to a real account or remote service, or with real credentials; a system-wide install, or an edit of shell profiles, user or system configuration. Until the word comes, or where it cannot be given, the check stays open as not measured, with what it needs, and the rest goes on. Load and active scanning are never run on production or against a side the project does not own, whatever the word.
- Never add `--force`, `--yes` or a confirmation option to get a test through against anything outside the scratch folder: it removes the program's own guard.

### What the result says

- Each item gets one word with its reason: held, broken, not measured (why), or not applicable (why); a result none of these fits is written in plain words and kept. The project's own result words win when it has them.
- Beside each result write the build version and path, system, shell, and whether it was a terminal or a pipe, as the `report` page does.
- Limits: only the failures you provoked were seen; a run through a harness says nothing about terminal behaviour.
- Never write "the program works" from one story. Write: "These calls, in this shell and system, gave these codes and outputs." Name what was compared with which version, and what was not run.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Is each result backed by the exact command, its exit code and both streams apart?
- Did you provoke failures, run with no terminal and pipe the output, or say why not?
- Did you read the files back, and keep all writing inside your scratch folder unless the person said otherwise?
- Has each clean answer a control that showed the same means can see the fault?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (the note alone sends nothing back); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for whoever judges the plan; on test-code and on the case author's page, each self-check line is a criterion for the critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- each result quotes the exact command, its exit code and standard output and the error stream apart; a verdict from screen text alone is a finding
- the failures tried are named, each with its code, its message and what changed; an error that ends as success and passes unreported is a finding
- the program is run as a script runs it (no terminal, piped, with a time limit) or this is said as not measured; a claim about scripts drawn from a terminal run alone is a finding
- for a command that writes, files are listed or read back before and after and writes stay in a scratch folder; a clean claim with no read-back, or a delete, overwrite or send outside it without the person's word, is a finding

## Examples

An invented tool, `stockbed`, keeps the plant stock of a nursery and uploads it to `stock.example`. The examples are a start, never a list.

- A failure. Weak: "`stockbed import bad.csv` prints an error, good." Good: "The same call: exit 1, standard output empty, the error stream names line 3 and the column; the stock file is byte for byte as before."
- Machine output. Weak: "`--json` output looks fine on screen." Good: "`stockbed list --json > out.json` with zero, one and 500 plants: a parser reads each file; progress went to the error stream."
- No terminal. "`stockbed remove rose </dev/null` with a time limit of 10 seconds: ends at once, exit 2, says to pass `--yes`; the rose is still listed."
- Old calls. Weak: "The new option works, expected outputs regenerated, all green." Good: "The nightly job's `stockbed export -o stock.csv` on both builds: exit 0 on both, the new build renamed the column `qty` to `quantity`. Breaking for the job; asked whether to keep the old name."
- A result line. "Interrupting an export: held for one interrupt after the first of 500 rows (build 2.4, Linux, bash, to a file): old stock file intact. Upload: not measured, it needs the person's word."
