# Dispatch (card C1-4 amendment): trim.py takes its default tail from the repository

task: t-4612
given: forge/tools/trim.py, forge/tests/test_token_tools.py
owns: forge/tools/trim.py, forge/tests/test_token_tools.py
non-goals: no change to the flags, the marker line, --keep, the CRLF match or the use with no --root (a pipe: `... | python -B forge/tools/trim.py`)
handoff: the report with the DoD run's output
edges: with `--root D` and no `--last`, N is `last` of the JSON object D/forge/trim.json, an integer of at least 1, when that file exists; with no file N stays 30; with no --root nothing is read and N stays 30; `--last` beats the file; a trim.json that cannot be read, or holds no such `last`, or a `last` below 1 is exit 2 naming the file
DoD: `python -m pytest forge/tests/test_token_tools.py -q`
siblings: none -- trim.py is the one reader of forge/trim.json
test: forge/tests/test_token_tools.py, one test: the file's `last` is the tail, the flag beats it, a `last` of 0 is exit 2 | expected from: this card

Why: a repository that wants a shorter tail for its CI logs should say so once, not in every command.

Change: trim.py reads D/forge/trim.json under --root for the default N.
