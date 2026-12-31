# t-11669CWD: a story's bug has one number (L-747CWD)

Written by the Lead itself (`dispatch_skipped`), 30.12.2026.

- What was wrong: the performer of the testing step named the bug files `BUG-01-...`, while the record gives each finding its own id, so one bug was called by two numbers in the bug files, the trace and the report.
- `factory/data/assignments.yaml`, story_test part 4: after "The file speaks the project's words" the brief says that a bug file gets no number of the performer's own, in its name or its text; it is named by what goes wrong; a number the project's practice or its tracker gives stays.
- `factory/docs/story.md`, the row on bugs: one file a cause, named by what goes wrong; the record alone numbers the bugs.
- Lines of code: 0. estimate: 0.
- project differs: a project whose practice or tracker numbers its bugs keeps its numbers. free agent: no command, a word of the story's brief only.
- similar: the free request's briefs ask for no numbered bug file (`free_execute`, `free_final`: read, no such word); not changed.
- friction: none.
- Checks: `go -C factory test -count=1 ./tools/rows ./tools/record` ok; `universality.py` rc 0. Seen again in the live check of 30.12.2026, which ran on the package before this change: two files, `BUG-01-...`, `BUG-02-...`.
