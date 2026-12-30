# A critic of another vendor on the free request package (27.12.2026, t-11136YTF)

A trial run on the owner's word of 27.12.2026 ("a trial run of the critic on the implementation of the free request;
let us see which errors another vendor finds there"), by `.claude/skills/other-vendor/SKILL.md`. Not one of the page's
three places: the package was built and accepted before the page landed.

The answer: 27 findings claimed, 22 real, 1 false, 4 taste by our critic's reread at source; 20 distinct real points,
6 of them new and blocking by our rules. The verdict with every mark: `forge/specs/reviews/20261227-free-request-other-vendor-review.md`.

## What was reviewed

`factory/tools/free/` at commit dcb4e5b526bb (origin/main; `git diff --quiet dcb4e5b526bb HEAD -- factory` was silent in
the main checkout): 6,260 nonblank lines of code outside tests (`cat` of the non-test `.go` files, `grep -c .`), 6,428
in tests. About 27 times the diff of the first measurement (230 lines), so it was cut by area into five parts, one
session a part:

| part | area | files |
|---|---|---|
| 1 | the launch of a stage, the next step, the cost ceiling | run.go, next.go, ceiling.go |
| 2 | the gates | gates.go |
| 3 | the questions to the person and their answers | ask.go, answers.go |
| 4 | the record, its state and its saving | state.go, record.go, save.go |
| 5 | the entry, the brief, the changes, the feed, the onboarding, the modes | free.go, entry.go, brief.go, changes.go, feed.go, onboard.go, mode.go, readonly.go |

## How it was run

The road of the page, by hand: `git archive dcb4e5b526bb` into a scratch folder, `task.md` and `input/` added, the
folder committed before each session (`git status --porcelain --ignored` empty each time); one session a part through
`measure/runs/20261226-cross-vendor-critic/run_codex_critic.py <tree> gpt-6.2-sol <this folder>/part-<n>`, one at a
time, in the exam home; no exam ran (the only `codex.exe` processes were the desktop app's).

`task.md` is a critic dispatch printed by `dispatch.py new` (t-11136YTF) with the part's files and the changes the file
tools force; no class of defect is named. The given names the design, the factory rules and six spec files of the free
request, to be searched and not read whole. Attached: `input/go-vet.txt` (`go vet ./tools/free/`: exit 0) and
`input/go-test.txt`. The local `go test ./tools/free/ -count=1` proved nothing: it met Go's ten-minute default with
eight tests still running and none failed (602.7 s), so the file states that and gives the CI of the same commit, run
52023414203, conclusion success, Go jobs go-crap4go, go-race, go-cover, go-windows, go-staticcheck all success
(`gh api repos/<owner>/<repo>/actions/runs/52023414203/jobs`).

Each folder `part-<n>` holds `review.md` (the session's answer), `price.json`, and `calls.jsonl` (what the session
read). `adapter.json` and `stderr.txt` repeat them and were removed, except in `part-2`.

## Session 2: the adapter refused a session that had run to its end

`part-2/price.json`: exit 17, "the tools sent are not ours and the three resource tools", 158.1 s, no result. The
vendor's session file in the exam home (`sessions/2026/12/27/rollout-2026-12-27T00-39-18-...jsonl`) shows two
`additional_tools` records, first the three resource tools, then `mcp__files` with Glob, Grep and Read, where session 1
wrote one record holding both; `measure/tools/codex_arm.py::sent_why` wants every record to equal the whole set. No
other tool was sent; the calls were Read 22, Grep 11, Glob 2 and one `list_mcp_resources`; the session reached
`task_complete`. Its last assistant message, 8,374 characters, was copied by hand into `part-2/review.md`: unproved by
the adapter (`unproved: exit 17`). Tokens and windows of that session are from the file's last `token_count` record.

## Price

| part | exit | wall | model requests | tokens in (cached) | tokens out | Codex windows after (5 h, weekly) |
|---|---|---|---|---|---|---|
| 1 | 0 | 265.4 s | 63 | [private] ([private]) | [private] | [private] %, [private] % |
| 2 | 17 | 158.1 s | -- | [private] ([private]) | [private] | [private] %, [private] % |
| 3 | 0 | 253.3 s | 63 | [private] ([private]) | [private] | [private] %, [private] % |
| 4 | 0 | 214.1 s | 48 | [private] ([private]) | [private] | [private] %, [private] % |
| 5 | 0 | 247.9 s | 66 | [private] ([private]) | [private] | [private] %, [private] % |

Carriers: `price.json` of each part; part 2 as said above. Before the run the windows stood at 12 % and 60 % (the last
row of the first measurement's price table; nothing else is known to have run between). So five sessions took 50
points of the five-hour window and 8 of the weekly one: 7 to 12 points of the five-hour window a session, against the
5 to 7 of the first measurement, whose given was smaller. No figure in money: Codex reports none.

Beside the sessions: the reread of the 27 findings at source by our critic, five tasks (t-11138YTF to t-11142YTF),
[private] tokens and 336 to 664 s each by the harness's completion notes; each wrote probe tests in its own
scratch export and ran them by `-run`.

## What follows

- The six new blocking points and the eight other new ones are work-list records for a Lead; the fixes tried by our
  critic stayed in its scratch copies.
- `codex_arm.py::sent_why` losing a paid answer is a work-list record of its own.
- For calibration row K22: real findings our own reviews had not named: 14 (6 blocking, 5 not, 3 known in part);
  sessions spent: 5.

Not measured: what our own critic would find in the same five parts on a fresh read; a Codex session with a shell; the
rate over more than this one package.
