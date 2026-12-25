# Local timing of the free request's commands, 25.12.2026

Why: in run thin-request-1 (`measure/runs/20261225-story-thin/README.md`) the agent's 84 calls of the factory program took 327 s, about 3.9 s a call, against 85 s for 105 calls (0.8 s a call) in a story run of the same day. Those numbers are the Architect's, taken from the transcripts on the owner's computer (tool call to tool result). The question of this run: which command of the free request is slow, and why.

**Result: no slow command; the first count was wrong.** On this host no command of the free request takes more than 0.5 s, whatever the project looks like. The one part whose time grows with the project is the change check (`factory/tools/changes`: two git calls and a hash of every changed or untracked file); it runs in `free start` (the baseline) and in each `free next` that follows a stage's return. Nothing here reaches 3.9 s a call. Nothing was fixed, and no work-list record was opened.

**The Architect's recount, after this timing** (not measured by this run; carrier: the Architect's split of the transcripts' tool calls on the owner's computer, 25.12.2026, session ca8be048, as its message to this track says):
- The first count took every shell command whose text held the factory's folder name as a call of the factory program, for example a check that writes its evidence into `.light-factory/`.
- Counted by the program actually started, thin-request-1 has 21 calls of the factory program, 8 s in all, the longest 0.8 s; `free next` with `free said` are 12 calls and 4.9 s.
- The 327 s were other commands: checks by hand through curl or node scripts 170 s, a stand reset 91 s, pauses, file reading.
- The story run of the same day: 15 calls, 23 s.
- So the 3.9 s a call was an error of the count, not a property of the factory; the recount agrees with the timing below.

## What was run

- Host: the cloud container (Linux, go1.26.12 through `GOTOOLCHAIN`), `main` at b5327136. Not the owner's computer: no Windows, no antivirus, a fast disk.
- `timing_walk_test.go.txt`: a throwaway test, placed as `tools/free/zz_timing_test.go` in a scratch copy of `factory/` and run once per shape with `N4_SHAPE=<shape> go test ./tools/free/ -run 'TestZZTiming$' -count=1 -v`. It walks one request of the test stub `happy` (plan, work, two checkers, final answer) and times every `start`, `next`, `status` and `said` call inside the test process. It is no part of the package.
- `timing.txt`: every timed call of the six walks, verbatim.
- Program start, measured apart on an installed package: ten `factory free status --task <id>` calls took 0.069 s in all (`time`, the real binary).

## Numbers (seconds, one walk per shape)

| shape of the project | `start` (takes the baseline) | `next` after a stage's return (the change check) | every other call |
|---|---|---|---|
| no git | 0.015 | 0.007 to 0.013 | at most 0.004 |
| small: 200 tracked files, clean | 0.024 | 0.013 to 0.018 | at most 0.005 |
| stale: 5,000 tracked files, every one touched (same content, new time) | 0.175 | 0.066 to 0.098 | at most 0.005 |
| many: 3,000 untracked files of 50 KiB | 0.166 | 0.166 to 0.171 | at most 0.004 |
| big: 30 untracked files of 20 MiB (600 MiB) | 0.492 | 0.423 to 0.425 | at most 0.005 |
| heap: 30,000 untracked files of 2 KiB | 0.489 | 0.006 to 0.011 (no baseline: too many files to record, one debt row, no check) | at most 0.004 |

In the four shapes with a baseline the walk stopped at the keep or undo question after the executor (mode `live`), so each of them shows two change checks; `no git` and `heap` walked to the end.

## What this does and does not say

- The estimate "the change check walking the project" is half right: it is the only part that grows, and it reads every changed and untracked file whole at every stage's end, the files of the request's own results included. On this host that is 0.4 s for 600 MiB.
- It could not explain 3.9 s a call: for that the change check would have to cost about 26 s at each of about ten stage ends. The recount above settles it: the factory's own calls took 8 s of the 327 s.
- On the owner's computer a call of the factory program costs about 0.4 s (8 s over 21 calls, the Architect's recount) against 0.007 s here. Why it is more there (the start of a program on that computer, the shell of the harness): estimate, not verified.
- Node N2 of `forge/specs/20261225-free-fixes-spec.md` asks the change question once a request; if the check then also runs once, its cost falls by the number of stages whatever the cause.
