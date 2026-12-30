# Brief: a request that was cut or stands on a pause (L-611IMT, L-612IMT, L-613IMT; the owner's words W-732IMT)

Read the three records and W-732IMT whole. The factory is the free request led by the chat's agent (one road, D-89IMT); no stage is launched by code.

## What the live check of 23.12.2026 showed (factory 1.1.0, the request r-bff061e3 of run story-1, cut inside `free_execute`; copies cut-1, cut-2)

1. `free next` on it writes `gate_return` with "`work.json` is missing" and hands the step back with "The stage has already run ... Repair only what is named below ... do not repeat work the record already shows". So the cut spends the step's one return, and a half-done step is told to write its report.
2. `free status` says `state: running` and "continue: factory free next". It names no step in flight, no time, no brief.
3. A fresh chat with the command and the words "Прошлый чат оборвался, когда проверяли Add to Cart. Продолжи с того места." started a NEW request, though it had read the old one's status. The old one stays open for good.
4. A fresh chat with the same words and no command never called the factory: it finished the work itself, no checker looked, and its answer does not say so.
5. A request in `waiting` refuses every `free start` until it is answered or ended (`entry.go::otherState`); a `running` one gives one line, `part_open_request`.

## Decided (the Lead), do not reopen

N1, the cut step.
- `next` over a step in flight whose own record file does not exist at all: the step was cut, or its worker forgot the file. The step is handed again with a text of its own: look at what the cut step left (the record folder, the evidence, the places the request writes to, the project's own changes since the baseline), trust none of it unread, finish what is missing, and only then write the record file. It is no return: the one return stays. Once per step in a row; a second time the same absence is an ordinary return.
- A checker cut before its reply: `needSaid` today asks for a reply nobody has. Its refusal also names the way on when that checker is gone.
- `free status` names the step in flight, since when, its brief, and both cases in one short text: the step returned -> `next`; the chat or the worker is gone -> what to run.
- The code cannot know whether a step is alive in another chat: the time of the last row is shown, the agent and the person judge.

N2, a continuation or a new request.
- `free start` with other requests open (in any state that is not ended) gives no number yet: it prints them, newest first, few lines each capped (id, ticket, when started, last moved, the step or what it waits for, the first words of the request) and what the agent does: the person's words clearly mean one of them -> go on with it by the command named; clearly new -> the same start with a flag that says so; unsure -> one question to the person naming the candidates in plain words. The person's words are data to compare, never matched by code.
- This replaces the hard refusal of `otherState` for a waiting request: the person may start a new one beside it knowingly. The danger that rule held (two workers on one stand, W-627LOQ) is said in the print.
- The command's own text (`.claude/skills/qa-factory/SKILL.md` and its siblings are printed from package data) covers words that ask to go on: its description says it is also for going on with a request of the factory that was cut or stands, so that a chat with no command finds it.

N3, the reminder.
- At a start, at most once in N days (default 7), the person is told how many requests wait for their answer and how many were cut, with the way to go on or to end them, for the person's eyes, in one or two lines the agent passes on. Nothing open -> nothing said, and no reminder is spent.
- The person's word changes N or turns it off ("remind me every day", "never"); it is kept as the project's other settings from the person are kept, with the words.

## Open for you
- The carrier of N and of the last reminder's time (look first at what `knowledge.yaml`, `knowledge-keys.yaml` and the journal already do; no new file when one of them fits).
- How a very old abandoned request leaves the list without the code ending it by itself.
- The onboarding request (`free start --onboard`): cut, repeated, and beside a standing request.
- Whether two of these nodes can be one build.

## Not in this spec
L-614IMT (questions before the end of a request, answers after it): the owner has been asked; name the seam only, where an ended request would be gone on with.

## Weigh
Minimal code (the goal is less code, any harness): prefer a text in `assignments.yaml` to a branch in Go; every new state has a way out; an unknown is said, never guessed. Universal: no language of the person, no harness name.

## Facts
Память: "оборван; незакончен; напомин; пауз" / "interrupted; unfinished; remind; open request" -- found: W-732IMT; W-654LOQ (a damaged file of an unfinished onboarding means the onboarding did not pass and a new one starts); W-627LOQ (two workers on one stand); L-265JGZ (story entry after a stop, done). Read each by its key.
facts: `next` on the cut request | `factory free next --task r-bff061e3` in cut-1 | `gate_return ... work.json is missing`, then stage_start attempt 2 `returned:true`
facts: a new chat with the command | run cut-2, [private] USD | rows `start ... LOCAL-2` for r-30c724d5; r-bff061e3 has no new row
facts: a new chat with no command | run cut-1, [private] USD | no `factory` call among its commands
readers (`python -B forge/tools/dispatch.py context --all --owns <the files>`, run at 2a07d291):
context: facts code found for the owns at HEAD 2a07d291 (names from HEAD, bytes from the working tree), never a verdict (scope: dispatch.py::READER_ROOTS less RECORDS; lists: MECHANISM, size_ratchet.MECH, less RECORDS)
mechanism: factory/data/assignments.yaml (MECH)
readers: factory/tools/free/entry.go: 0 outside owns
readers: factory/tools/free/next.go: 1 outside owns: forge/mechanisms.json
readers: factory/tools/free/run.go: 3 outside owns: factory/tools/free/gates.go, factory/tools/free/onboard_test.go, forge/archive/20261219-free-road-safety-hook-profile-c-draft.md
readers: factory/tools/free/state.go: 0 outside owns
readers: factory/tools/free/free.go: 1 outside owns: factory/tools/knowledge/knowledge.go
readers: factory/data/assignments.yaml: 15 outside owns: factory/tools/collect/collect_test.go, factory/tools/exit_check/check_test.go, factory/tools/free/ask.go, factory/tools/free/brief_test.go, factory/tools/free/run_test.go, factory/tools/free/state_test.go, factory/tools/rows/assignments.go, factory/tools/rows/assignments_test.go, factory/tools/rows/package.go, factory/tools/rows/rows_test.go, factory/tools/rows/walk_check_test.go, forge/archive/20261219-free-road-safety-hook-profile-c-draft.md, forge/archive/20261219-release-addresses-outgoing-b-draft.md, forge/archive/reviews/20261215-selfcheck-actions-plan-review.md, forge/mechanisms.json
readers: 1 files not read (absent, binary, not UTF-8 or over 1 MiB): factory/tools/free/testdata/gates/ok/out/a.png
