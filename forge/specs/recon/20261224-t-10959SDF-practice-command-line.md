# t-10959SDF digest: testing a command-line program, one change or story

Scope: a CLI tool, a script others call, a terminal program. Full-screen (TUI) programs are a gap: clig.dev says it does not cover them.
Web was reachable; gnu.org and the 12-factor article were not (see Trail). Lines tagged `synthesis` are inference. URLs in [..] are keys from Sources.
Fetched pages were read as text extracts, in the parts relevant here.

## Sources
- [clig] Command Line Interface Guidelines, https://clig.dev/ -- open practitioner guide; read output, errors, flags, interactivity, signals, configuration, env vars, future-proofing.
- [posix12] POSIX.1-2024 Utility Conventions, https://pubs.opengroup.org/onlinepubs/9799919799/basedefs/V1_chap12.html -- standard; read 12.1, 12.2.
- [posixsh] POSIX.1-2024 Shell Command Language, https://pubs.opengroup.org/onlinepubs/9799919799/utilities/V3_chap02.html -- standard; read 2.8.2 exit status.
- [posixenv] POSIX.1-2024 Environment Variables, https://pubs.opengroup.org/onlinepubs/9799919799/basedefs/V1_chap08.html -- LANG, LC_ALL.
- [posixren] rename(), https://pubs.opengroup.org/onlinepubs/9799919799/functions/rename.html
- [posixwr] write(), https://pubs.opengroup.org/onlinepubs/9799919799/functions/write.html -- EPIPE, SIGPIPE.
- [nocolor] https://no-color.org/ -- informal standard.
- [xdg] https://specifications.freedesktop.org/basedir-spec/latest/ -- config base directories.
- [gitst] https://git-scm.com/docs/git-status -- a real tool's stable script format.
- [gitattr] https://git-scm.com/docs/gitattributes -- line endings.
- [sysexits] https://man.freebsd.org/cgi/man.cgi?query=sysexits -- BSD exit code man page.
- [absg] https://tldp.org/LDP/abs/html/exitcodes.html -- Bash guide appendix, reserved codes.
- [argparse] https://docs.python.org/3/library/argparse.html -- errors, allow_abbrev.
- [subproc] https://docs.python.org/3/library/subprocess.html -- run(), returncode, timeout.
- [pysig] https://docs.python.org/3/library/signal.html -- note on SIGPIPE.
- [bats] https://bats-core.readthedocs.io/en/stable/writing-tests.html ; gotchas https://bats-core.readthedocs.io/en/stable/gotchas.html
- [tscript] https://pkg.go.dev/github.com/rogpeppe/go-internal/testscript
- [rustbook] https://rust-cli.github.io/book/tutorial/testing.html
- [assertcmd] https://docs.rs/assert_cmd/latest/assert_cmd/
- [trycmd] https://docs.rs/trycmd/latest/trycmd/
- [click] https://click.palletsprojects.com/en/stable/testing/
- [pytmp] https://docs.pytest.org/en/stable/how-to/tmp_path.html
- [msdesign] https://learn.microsoft.com/en-us/dotnet/standard/commandline/design-guidance
- [pwsh] https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_parsing
- [msargv] https://learn.microsoft.com/en-us/cpp/cpp/main-function-command-line-args
- [heroku] https://devcenter.heroku.com/articles/cli-style-guide -- vendor style guide.

## Practices worth carrying
1. Arguments: try the short and long form of each changed flag; `--flag v` and `--flag=v`; flags in another order and around the subcommand. [clig] [posix12] (Guideline 11: order of different options should not matter.)
2. `--` then an operand starting with `-` (a file named `-x`): it must be treated as an operand. `-` where a file is expected: stdin or stdout, if documented. Grouped short flags. [posix12] (Guidelines 5, 10, 13; 13 leaves `-` implementation-defined outside the standard utilities).
3. Bad input, one at a time: unknown flag, mistyped subcommand, missing value, wrong type, repeated flag, two flags that exclude each other. Expect a refusal naming the problem, non-zero exit, nothing changed. Repeated and conflicting flags have no universal answer (POSIX: undefined or order-based): read the docs, else ask. [posix12] [clig] ("Check early and bail out before anything bad happens")
4. Abbreviations: check whether a prefix of a long flag is accepted; Python argparse accepts unambiguous ones by default, so adding a flag can break a caller's abbreviation (`synthesis` on the breakage). [argparse]. clig forbids arbitrary abbreviations of subcommands. [clig]
5. Exit code: assert it on every run. 0 only on success, non-zero on failure, different documented codes for the main failure modes. Include partial failure (one of three files fails: `synthesis`). [clig] ("Return zero exit code on success, non-zero on failure")
6. Streams: capture stdout and stderr apart. Data and machine-readable output on stdout; logs, errors, progress on stderr. Redirect stdout to a file and read it: nothing but data. [clig] [heroku]. Note bats `run` merges both unless `--separate-stderr`. [bats]
7. Machine output (`--json`, `--plain`, porcelain): parse it with a parser, also with zero, one and many results and with odd values (space, quote, newline, non-ASCII: `synthesis`); compare field names and order with the previous version. A stable script format must ignore user config and colour. [gitst] [clig]
8. Help and version: `-h` and `--help`, also per subcommand and appended to other args; the help lists the changed flag with the real default; run with no args. Do not run `-h` on an unknown tool's destructive command without reading it first (`synthesis`). [clig]
9. Stdin: a pipe, a redirected file, empty (`</dev/null`), large, binary, no final newline; and a command expecting a pipe run at a terminal must not just hang (help or a message). [clig] for the terminal case; the list of kinds `synthesis`. Set a timeout on every run so a hang is a result. [subproc]
10. Not a terminal: pipe the output and look for escape codes, spinners, pagers, prompts. Colour off when the stream is not a TTY, when NO_COLOR is set and non-empty, TERM=dumb, or `--no-color`; test NO_COLOR empty too. [clig] [nocolor]
11. Interactivity: prompts only when stdin is a TTY; with no TTY or `--no-input` it fails saying which flag to pass; every prompted value can be given by flag; a password is not echoed and not accepted as a plain flag value (leaks to `ps` and history). [clig]
12. Config precedence: set the same key to different values at each level and see which wins; clig's order is flags, environment, project config, user config, system config. Also unset, empty, and malformed config. [clig]; XDG: empty or unset XDG_CONFIG_HOME means $HOME/.config, a relative path there is ignored [xdg]; LC_ALL overrides LC_* and LANG [posixenv].
13. Paths: run from another working directory; relative path, path with spaces, non-ASCII, missing file, a directory where a file is expected, no read or write permission; each failure names the path (`synthesis`; clig's example error is "Can't write to file.txt" with the fix). [clig] sysexits separates usage, data and missing input [sysexits].
14. Interruption: Ctrl-C (SIGINT) during work exits soon, says something; then look for half-written files and rerun. [clig] (also: "expect to be started in a situation where clean-up has not been run")
15. Closed pipe: `tool | head -n 1` must end without a traceback; in Python this shows as BrokenPipeError unless handled. [pysig] [posixwr]
16. Side effects: snapshot the directory before and after; `--dry-run` changes nothing and names what would change; run the same command twice (idempotence); files touched that were not passed as arguments are questions. [clig]. Atomic replacement: a writer that renames a temp file over the target keeps the old or the new one visible [posixren]; check by interrupting, no truncated target (`synthesis`).
17. Encodings and line endings: non-ASCII in args, files and output; input with CRLF and with LF; check the bytes of output files, not the screen (`synthesis`). Git can check out CRLF on Windows by default when text is set and no eol config exists, which also alters golden files. [gitattr]
18. Platforms and shells: quoting is the shell's and the runtime's, not the tool's alone. PowerShell re-parses arguments before passing them to native programs (`--%` stops it) [pwsh]; Windows C runtime has its own quote and backslash rules [msargv]. Run on each OS/shell the project claims, else say not measured (`synthesis`).
19. Compatibility: rerun old invocations (from docs, CI, scripts in the repo) on the new build; flags, subcommands, config keys, env vars and exit codes are interfaces; additive output is usually fine for humans, not for parsers; a removed or renamed one needs a warning first. [clig] [heroku] [msdesign] ("Once you create a CLI, it is hard to change it")
20. Errors read by a person: says what failed and what to do, no raw stack trace for expected errors, key information at the end. [clig]

## Exit status facts (verified twice)
- Shell: command not found 127; found but not executable 126; ended by a signal: greater than 128. Read in [posixsh], then fetched a second time and re-grepped: same wording.
- [absg]: 1 general, 2 misuse of builtins, 130 Ctrl-C, values above 255 wrap modulo 256; proposes user codes 64-113. [sysexits] defines 64 = usage error and others but says the interface is "deprecated" and "Its use is discouraged". Sources disagree: no universal code table; the tool's documentation decides.
- [argparse] invalid arguments: message to stderr, exit status 2.
- A test harness may report a signal differently: Python returncode is -N [subproc]; a shell shows >128 [posixsh].
- [pysig]'s sample exits 1 on a broken pipe.
- Windows exit code is the value given to ExitProcess or returned by main: https://learn.microsoft.com/en-us/windows/win32/procthread/terminating-a-process

## The four depths
One story, e.g. "add `--format json` to `list`".
- A quick look: run `--help` and the version of the build under test; run the new behaviour once, one bad input once; print the exit code each time; look at stderr apart from stdout. Read-only commands only. `synthesis` on the selection; checks from [clig].
- A manual check: in a fresh temporary directory with a controlled environment (HOME, config vars, NO_COLOR, locale set on purpose): the story's flows, then stdout redirected and piped, stdin piped and empty, unknown and conflicting flags, a missing path, Ctrl-C if the command runs long, before/after file listing. Record each command, both streams, the exit code, OS and shell. `synthesis` on the set; [clig] per behaviour.
- Written test cases: each case states start state (files, env, config, cwd), the exact argv (and which shell, if quoting matters), stdin, then expected exit code, expected stdout, expected stderr and files after. `synthesis`; argument shape from [posix12].
- Autotests: run the built program as a subprocess with an argument list, not a shell string (`synthesis`), capture both streams and the code, set env, cwd and timeout [subproc]. Tools, as examples: Bats `run -1 cmd`, `--separate-stderr` [bats]; testscript: fresh work directory per script, HOME=/no-home, `[!] exec`, `stdout`/`stderr` patterns, `cmp`, `[unix]` conditions, `ttyin` for a pseudo-terminal [tscript]; assert_cmd: run the crate binary, `env`, `write_stdin`, `timeout`, `code(42)` [assertcmd]; click CliRunner is in-process, returns exit_code and output, not thread-safe, so it is not proof of the installed binary (the last clause `synthesis`) [click]. Temporary directory per test [pytmp] [tscript].
- Golden / snapshot output: trycmd keeps `.stdin/.stdout/.stderr` and `.in/.out` directories; TRYCMD=dump or overwrite regenerates [trycmd]; testscript UpdateScripts rewrites expectations from actual output [tscript]. Risk (`synthesis`): overwriting makes today's output the expectation; a regenerated golden file is reviewed line by line against the requirement before it counts.
- Unit tests of extracted logic and black-box tests of the whole program are complementary [rustbook].

Pitfalls: in bats, `run cmd | jq` parses the pipe outside `run`, so the check always succeeds; a bare `! cmd` fails the test only as the last line [bats].

## Where the expected behaviour comes from
1. The requirement or story, then the project's own help text, manual page, README, documented exit codes and output format. A README can state behaviour on good and bad input [rustbook].
2. The project's own consumers: scripts, CI jobs and docs that call it (`synthesis`).
3. A convention, named, as a candidate only: POSIX Utility Syntax Guidelines [posix12], clig.dev [clig], NO_COLOR [nocolor], XDG [xdg], platform style guides [msdesign] [heroku]. GNU Coding Standards: not fetched. POSIX itself says some standard utilities do not conform [posix12]; msdesign says the .NET CLI does not follow all POSIX conventions. So a departure from a convention is a question, not a bug (`synthesis`).
- Conventions differ: NO_COLOR [nocolor] vs Heroku's COLOR=false [heroku].

## Positive control
- Show each kind of assertion can fail: expect a wrong exit code, a wrong golden line, text on the wrong stream; see red; restore. `synthesis`; sources found none that prescribes it.
- Before trusting "nothing changed" (dry-run, refusal), show the same listing or diff does detect a real change in the scratch directory (`synthesis`).
- Before trusting "no colour when piped", see escape codes once on a real or pseudo terminal (testscript `ttyin` attaches a terminal to input, not to stdout/stderr, so that is not enough for output) [tscript] (the conclusion `synthesis`).
- Check which binary ran: full path and version, not whatever is first on PATH (`synthesis`).

## Limits that need the person's word
- clig rates danger: mild (delete one file), moderate (delete a directory or a remote resource, hard-to-undo bulk change), severe (a whole application or server); confirmation, `--dry-run`, typed name or `--confirm=` [clig]. These are design rules for the tool; the tester limits below are `synthesis`.
- Ask before running: anything that deletes or overwrites outside a scratch directory made for the run; sends mail or messages, publishes, deploys, pushes; talks to a real account or remote or uses real credentials; installs system-wide or edits shell profiles or user config.
- `--force`, `--yes` and `--confirm` remove the tool's own guard: not added to get a test through.
- `--dry-run` is itself under test: do not trust it on real data until shown to change nothing.
- Secrets never go in argv or in captured evidence [clig] (argv leak).

## False conclusions to avoid
(All `synthesis`.)
- "Works on every platform and shell": only the OS, shell and terminal run are covered; name them.
- "Safe to script against": one story does not prove output stability; say which flags, codes and fields were compared with which previous version.
- "Exit codes are right": only the failures provoked were seen.
- "Handles interruption": one Ctrl-C at one moment says nothing about other moments.
- "Golden tests pass" after regeneration proves only that output equals itself.
- An in-process runner passing is not proof the installed command starts.
- A run through a test harness (no TTY) says nothing about terminal behaviour.
Honest report line: held (command, exit, evidence) / broken (command, expected, seen) / not measured (why: no Windows, no TTY, forbidden to send) / not applicable (why: the command reads no stdin); plus build version, OS, shell, terminal or piped.

## Overlap with shipped pages
The new page can point at these instead of restating:
- api-and-contract: "The expected answer comes from the requirement and the published description, never from what the interface answers today"; "name who consumes the interface" and name each change "compatible or breaking"; "compare the two builds' answers to the same requests". Note: its Outcome lists "an HTTP endpoint, a GraphQL field, a remote procedure, a message" and does not name a command line.
- test-design: "send each invalid value on its own"; "cover every pair of values" (flag combinations); "the same inputs to the old and the new version"; "Edges of input"; "model it before choosing examples" (the state and order technique).
- test-data: "removed afterwards by what its own setup created"; "No production id, environment constant, credential or real person's data".
- test-code: "would go red on the build before the change"; "Wait for an observable event, never for time"; "A test command ends by itself"; "read the state through another route".
- manual-pass: "for an API or a command line, a secret-free request or command, the response or output with the exit code"; "A step impossible in the product is never worked around"; "Proof is a file made by the project's capture command".

## Trail
Queries: WebSearch "12 Factor CLI Apps Jeff Dickey exit code stderr flags". Other pages were fetched directly from known URLs with curl.
Fetched (HTTP 200): every URL under Sources, plus the Windows terminating-a-process page; also https://docs.rs/assert_fs/latest/assert_fs/ and https://docs.rs/snapbox/latest/snapbox/ (index pages, not relied on).
Refused or failed:
- https://www.gnu.org/prep/standards/html_node/Command_002dLine-Interfaces.html (and _002d_002dhelp, _002d_002dversion): connection reset; WebFetch returned 503.
- https://www.gnu.org/prep/standards/standards.html and https://gnu.org/prep/standards/standards.html: connection reset.
- https://www.gnu.org/software/bash/manual/html_node/Exit-Status.html: connection reset.
- https://medium.com/@jdxcode/12-factor-cli-apps-dd3c227a0e46: HTTP 403; not used (clig.dev cites it).

## Not done
- GNU Coding Standards (--help, --version) not read; clig.dev stands in.
- 12-factor CLI article not read.
- Full-screen terminal programs; shell completion; concurrent runs of one tool; installers and packaging; non-POSIX signals on Windows (Ctrl-C/Ctrl-Break handling).
- No source found that prescribes a positive control for CLI tests.
- No command was run against any tool; nothing here is a measured result.
