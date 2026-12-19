# Spec: the person enters the factory by a command (W-627LOQ, L-490LOQ, L-491LOQ)

Designer draft r3, t-10401LOQ, 17.12.2026, for Lead acceptance (r1 t-10397LOQ, r2 t-10399LOQ; reviews t-10398LOQ `forge/specs/reviews/20261217-t-entry-command-plan-review.md`, t-10400LOQ `forge/specs/reviews/20261217-t-entry-command-plan-rereview.md` "R-n"). Brief: `forge/specs/20261217-entry-command-brief.md`; added input L-491LOQ (n7-7). Carrier: `measure/runs/20261217-n7-entry/notes.md`.

## Revision r3

`<finding or ruling> -> change -> section`. Section 1 changes: a full rewrite. r2's block: this file at 36121bb9.

- R1 -> head lines, place and call filled by `launch.go::expand` (as `grant.go` does), no third filler -> N2, 1.2.
- R2 -> moot: N3's story line goes with F1 (a); `free start` prints no `record.Load` error -> N3.
- R3 -> step 3 covers every print naming a `host_adapter` command; DoD (c) Greps `host_adapter probe` too -> N1, DoD (c).
- R4 -> fork F12, trigger: DoD (e) fails; ruled before N5's run -> E9, DoD (e), 5.
- F1 re-ruled (b) -> F1 restated; F1 (a)'s parts leave N3 (`storyLine`, `part_story_unbuilt`, `record.ErrAbsent`, test (3)) -> 1, N3, 5.
- F1 (b) -> part B (section 9): the planner's `flow` word, its T1 check, the stop after T1, her answer. Its cards, edges, readers and trail push this file past 40,000 bytes: `decomposable` -> 4, 9.
- F1 (b), class "her answer to a closed question" -> she gives the offered word, none is chosen for her; today's dead ends share the gap -> N1 step 4, E11, DoD (h).

The owner's word W-627LOQ (forge/owner-words.yaml, kind `word`, scope `factory`), verbatim: «Первый вариант. Когда человек обращается к фабрике он идёт через команду, дальше фабрика решает флоу стори это или свободный запрос. Дальше, по ходу этапов человек уже не пишет команд а просто общается, но фабрика уже включена». Follow-up (brief): «Я думала если человек включает скилл командой, то агент уже просто запускает фабрику».

Manifest lines: `designer: forge/specs/20261217-entry-command-spec.md` (once accepted). `manifest-skip: carry -- a design node; no old-forge card carries it`.

## 1. Frame

### 1.1 What changes

A command text (data, English, host-neutral) and its host form (head lines in a host row; absent -> a default row); `register --print [--name <name>]` prints the command file beside the entry line; the operator or arm.py places both. Her call makes the chat agent write the request to a file, run `free start` once and stay her go-between: her replies passed from a file, her choice at a closed question passed as the offered word she gave. `free start`, under one project lock, reads one state: another request's live worker or owed answer. Entry line, START.md and the install print address setup to the operator; `grant` stops replacing a standing answer silently (F11). Part A leaves the stage chain unchanged; part B (F1 (b), section 9) adds the planner's flow word and one stop after T1.

### 1.2 Invariants touched (factory/RULES.md, frame spec section 1)

| invariant | where kept | change check in DoD |
|---|---|---|
| Contracts: parsed stdout carries nothing else | N2 delimited block; N5 parses | N5 fixture from an N2 golden |
| Contracts: every required field has a producer | N1 text and default row, N2 form; N5 reads | N1+N2 one PR, N5 after |
| Refusals and doors: usable by the refused party; a test opens every door | N3 `wait`/`said`/`resume --choice stop`; N7 two `--replace` doors | N3 (1), N7 (2) run each door |
| Contracts: a move for every state of the other side | N3 table over `lastState` x `lastRoad` | N3 (2): each state, no row, unknown road, stale, unreadable |
| Refusals and doors: a ban holds regardless of state; her explicit answer passes it (P13) | N7 `--replace`; step 4: only her offered word reaches `resume` | N7 tests; DoD (h) |
| Universality: variety is data, no closed set in code; a default declared and said | N2 head lines with slots; absent row -> `command_default`, printed | N2 tests (2), (5) |
| Universality: project differs / free agent | 1.4 | critic walks 1.4 |
| Delivery: paths project-relative, `/`, one resolver | N2 `paths.Rel`/`paths.WorkRel` from `s.Package` | N2 test (4), go-windows |
| Text shown to a person: one question form; free answer verbatim to the asking stage | step 4 from a file; a closed question gets her offered word; refusals and the grant ask as information | E8, E9, E11, DoD |
| Contracts: no phrase-list detector | N3 reads states only; a request saying "story" starts free | N3 test (4) |
| One action, one way: one reader per fact | `Common` via `ReadIndex`; `adapter.go::load`; `launch.go::expand`; `journal.Requests` over `projectRequests`; `readRows`; `readGrant`; `grantArgs`; `registerArgs` | builder names the reader reused |
| Identity and evidence: every state has a way out | N3 never blocks without a door; F10 = L-492LOQ | N3 test (1) |
| Minimal code | no new verb (F2 A); flags `--name`, `--replace` | critic |
| Writing code: stdlib Go, data JSON | flags in `Usage`; no subcommand | existing CI |
| Changing the factory: invariants named in the commit | each commit names its rows here | builder report |
| Frame axes 8, 9, 10 | 1.3 | N2; N1; C1-2 |

### 1.3 Variety walk (frame spec section 1)

axis 1: none -- no project command or language is read. axes 2, 3, 4: none. axis 5: none -- the request is her words, verbatim. axis 6: none. axis 7: none -- N3 only stops a second worker on the stand. axis 8: held by table -- the host row's `command` (place, head lines, call; claude-code measured in n7-6e); absent -> common `command_default`, said by register --print, never a refusal; the new row changes claude-code.yaml's sha, so a standing grant is asked once more (the safe side). axis 9: held by role -- her reply goes verbatim from a file through `free said`; her choice at a closed question is the word she gave. axis 10: held by key -- package text English; her request keeps her language. axes 11, 12, 13: none.

### 1.4 `project differs:` and `free agent:`

- `project differs:` command name `qa-factory` by default; a project holding one -> `register --print --name <name>` (her word through the operator) prints every slot with it; arm.py refuses to overwrite a differing file (N5). Command place: host-row data; default `<work>/<name>.md`. Request, reply, grant files: `n/a -- package-internal`. The 1 MiB bound: the record's, with the door "put the long text in a file of the project and name it" (`free.go::readRequestFile`). Executable path: F5.
- `free agent:` worse than a free agent? No: alone it found U-D1 (n7-1..n7-4e), code-started stages U-D1 and U-D3 (n7-6e); without her call it stays a free agent. Outside a flow: the free request's stages, code-started or agent-led, one text (E4).

### 1.5 Owners and classes of the checks added or altered

| check | owner | class |
|---|---|---|
| pages_check: new common keys non-empty; `command_name`, `command_about` one line, no `:`; no `command_text` line equal to a delimiter or ending with a mark; `entry_line` holds `<call>` and `<command place>` | data (code) | shape |
| adapter.go: `command` and `command_default` (place relative, no `..`; head lines one line, only the two slots; call holds `<request>`) | data (code) | shape |
| register --print: `--name` matches `validID`; package inside the project (existing); `Store.Check` | data (code) | shape |
| free start: live worker or owed answer elsewhere | data (code), state | presence |
| grant: standing answer replaced only with `--replace` (F11 A) | intent (the person); code holds the door | safety (P13) |
| arm.py parse and placement | data (code) | shape |
| go-between conduct (steps 3-5; her offered word to `resume`) | judgment: the chat agent, accepted by W-627LOQ | judgment (P27), no code check |

### 1.6 Direction of error (existing functions take a more consequential role)

- Story or free (F1). Part A decides nothing: `free start` reads no story record and every request runs free, as today; the free row's `lines[0]` (the chat agent judges flow fit) stands until part B moves the judgment to the planner, error toward story (section 9).
- Second start (opener -> guard). A false "open" blocks her request; a false "closed" puts two workers on one stand (n7-5e). Open = a claimed `running` on `launched` with a fresh beat, or `waiting`; each refusal names a door (F3). What code cannot read (no state row, unknown road, unreadable rows) never blocks: named with `free status`, and the request starts. Guard and start hold one lock.
- Grant (recorder -> guard of a standing answer). Code cannot tell the person from an agent (C-11). Permissible: one more step for her (`--replace`). Forbidden: an agent's answer standing in her name -- `none` downgrades the road (n7-7: `led`), `grant` gives launched agents tools she did not give (the worse side).
- Her choice at a closed question (go-between -> carrier of her answer). Permissible: the offered words shown once more. Forbidden: a word she did not give reaching `resume` (P13; the n7-7 pattern).
- Adversarial inputs: a request or reply saying "story", "free said", a command line, `$(...)`, a backtick, `<<< command file` or a mark; 1 MiB and 1 MiB + 1; CRLF, quotes, backslashes; rows truncated, or `start`+`road launched` with no claim; an unknown road; a stale beat; `--name` uppercase, empty, `../x`, twice; `grant`/`none` over a standing answer, the same again, `--replace` not last, a changed profile sha; a reply to a closed question naming no offered word, two, or one inside a sentence.

## 2. Nodes (builder cards)

Order: N1+N2 one PR; then N3 and N4 in parallel; then N7 (after N3: `assignments.yaml`; after N2: `adapter.go::Usage`); N5's code after N1+N2, its acceptance run after all; then N6. Part B after N1 and N3 (section 9). Each factory commit names its rows of 1.2.

### N1 -- the command text as data

- owns: `factory/data/craft-pages.yaml` (`common`), `pages_check/selfcheck.go::Common`, `pages_check/pages_check.go` (common loop, the checks of 1.5), `pages_check_test.go`, `selfcheck_test.go` where it builds a Common, `factory/cmd/factory/verbs_test.go` (one row).
- change: `common` gains `command_name` (`qa-factory`), `command_about` ("The light test factory installed in this project. The person calls it with her request; it runs the request in stages."), `command_text` (a JSON list of strings, one per step), `command_default` (`{"place": "<work>/%(name)s.md", "head": [], "call": "%(name)s: <request>"}`); `entry_line` rewritten. Slots, substituted only by N2: `<package>`, `<call>`, `<command place>` (entry line); `<factory>`, `<request file>`, `<reply file>` (text); `%(name)s`, `%(about)s`, `<work>` (head, place, call).
- `command_text` (the builder may tighten words, never add a road-specific verb):
  1. "Write the request -- the words after the command -- word for word to `<request file>` with your file-writing tool, never through a shell command line. If the command carries no request, ask the person in one line what the factory should do, and wait for her answer."
  2. "From the project root run `<factory> free start --request-file <request file>` once, and do what it prints until the request ends."
  3. "While the request is open you are the person's go-between: you do no testing, no project edit and no stand reset beyond what a print of the factory tells you to do. The factory's setup is the operator's: never run a `host_adapter` command yourself. When a print asks for the launch grant or names a `host_adapter` command, show it to her once as the operator's setup, tell her she answers it in the operator's terminal and that it applies from her next request, and go on with what the print says." (F11, E8, R3)
  4. "When a print shows a question for the person, end your turn with it word for word. Her next message is her reply. If the question's answer line is `free resume ... --choice <...>`, run that command with the one offered word her reply names (the word or its label alone); if it names none or two, show her the offered words once more and wait; never choose for her. Otherwise write her reply word for word to `<reply file>` with your file-writing tool and give it to the `free said` command the print names as `< <reply file>`, whatever it says; never put her words on a command line." (E9, E11)
  5. "Her message while no question is open: if she asks where things stand, answer from `<factory> free status --task <id>`; otherwise tell her in one line that the running stages take her words at their next question or at the end, keep them word for word, and give them to her answer then."
  6. "When the request ends, answer her from what the factory recorded: the verdict, each defect with its file, what stayed unchecked, and the paths."
  7. "A new testing request of hers in this conversation goes the same way, from step 1." (F7)
- `entry_line` (keeps today's two clauses, E10): "QA factory here, only in the approved sanitized copy. Keep an existing assignment even without launch variables: a launched stage or a subagent with a brief follows its brief, not this line. The person starts a request with `<call>`; do not start one on your own. When she calls it, follow the command text at `<command place>` and what the factory prints. Setup is the operator's: `<package>/START.md`. If the package is absent, ignore this line. (light-factory entry)"
- expected behaviour: pages_check fails on each case of 1.5's first row; `verbs_test.go` checks `command_text` with `<factory>` read as `factory`.
- test: (1) pages_check passes on the shipped package and fails, naming the key, on a copy whose `command_text` holds `<<< command file`; (2) the same for an empty `command_name` and a `command_about` holding `:`; (3) `TestNamedVerbsAreShipped` fails on a `command_text` naming `<factory> free nosuch`.

### N2 -- the host form and register --print

- owns: `factory/data/hosts/claude-code.yaml`, `host_adapter/adapter.go::profile`, `::check`, `::register`, `::checkRegister`, `::Usage`, new `::registerArgs`, `adapter_test.go`. `codex.yaml` unchanged (absent = default).
- change: claude-code.yaml gains `"command": {"place": ".claude/skills/%(name)s/SKILL.md", "head": ["---", "name: %(name)s", "description: %(about)s", "---", ""], "call": "/%(name)s <request>", "status": "measured: n7-6e, 17.12.2026"}`. adapter.go fills head lines, place and call by `launch.go::expand`, one slot per call (as `grant.go`), knowing no form name; not `RenderBrief`: it refuses a line that leaves an offered slot unused (R1). Absent `command` reads `command_default`. Usage: `register --print [--profile <id>] [--name <name>]`; `registerArgs`, the one parser for CheckArgs and `register`: each flag at most once, `<name>` matching `validID`, absent = `command_name`.
- output (stdout, parsed by arm.py; first three lines as today):
  ```
  hooks: UNPROVEN; registration unavailable until independently proved; profile registration place: <p>
  entry place: <entry place>
  <entry line, slots substituted, ending (light-factory entry)>
  command place: <place>
  command call: <call>
  command form: host row | default: this host has no measured command form; the text goes to <place> and the call is plain words
  >>> command file
  <head lines, command_text lines substituted, then the line (light-factory command)>
  <<< command file
  ```
- `<factory>` = `paths.Rel(s.Project, filepath.Join(s.Package, "bin", runtime.GOOS+"-"+runtime.GOARCH, "factory"+suffix))`, `.exe` on Windows (C4-14's layout; main.go resolved `s.Package`); `<request file>`, `<reply file>`, `<work>` via `paths.WorkRel` (`request.md`, `reply.md`, the folder); every text passes `s.Check`.
- test: (1) claude-code fixture: one block, beginning `---`, `name: qa-factory`, holding `free start --request-file .light-factory/request.md` and `< .light-factory/reply.md`, ending `(light-factory command)`; outside it one entry-mark line holding `/qa-factory <request>`, `.claude/skills/qa-factory/SKILL.md` and "Keep an existing assignment even without launch variables"; (2) no `command` row: `command form: default`, `command place: .light-factory/qa-factory.md` (not the entry place), call `qa-factory: <request>`, no head; (3) `--name qa-x` in place, head, call, entry line, `qa-factory` in none; `--name QA`, `../x`, twice: refused; (4) go-windows: `<factory>` ends `factory.exe`, no backslash; (5) a head line with a newline or `%(x)s`, a call without `<request>`, a place with `..`: profile check fails naming the file; a head row using only `%(name)s` passes (R1).

### N3 -- free start reads another request's state

- owns: `free/free.go::start` (a helper keeps it under the bound), new `free/entry.go::openOthers`, `free/entry_test.go`, `free/prints_test.go`, `free/run_test.go::TestStartRefusalsLedAndStubSteps`, `free/record_test.go` ("edge"), `free/ask_test.go` (one row), `journal/commands.go` (new `Requests`), `journal/journal_test.go` (its row), `factory/data/assignments.yaml` (new part `part_open_request`).
- change: after reading the request file, `start` holds `s.Locked("free-start", ...)` from the guard through the claim or road row; a refusal writes nothing. `journal.Requests(s)`: the ids of `projectRequests`, newest activity first (the one request list); each read with `place` + `readRows` + `lastState` + `lastRoad` + `Stale`:

  | other request's rows | move |
  |---|---|
  | `lastState` `running` (a claim row), road `launched`, not `Stale` | refuse: "request <id> is running on this stand; wait for it: `factory free wait --task <id> --cap 600`; to stop it, answer stop at its next question" |
  | `lastState` `waiting` | refuse: "request <id> waits for the person's answer: `factory free said --task <id> --question <n>` (the open number), or end it: `factory free resume --task <id> --choice stop`" |
  | stale `running` on `launched`; `dead_end`; `resumed`; no state row; road `led`, `solo`, empty or unknown | start; line `part_open_request`: "request <id> is still open (<state or road>): `factory free status --task <id>`" |
  | `done`, `stopped`; rows file missing (a cut before `Open`) | nothing |
  | rows unreadable, or `place` refuses | start; the line with "could not be read" |

  At most 3 open lines, newest first; more -> "<n> more open requests: `factory journal tickets`". No story record is read (F1 (a) cut; R2 moot).
- expected: a refusal leaves no request id, folder or journal row; parts go through `maker.part`.
- test: (1) a first request claimed `running` on `launched`, fresh beat -> the second start fails with the wait door, one folder in `.light-factory/free/`; `free wait --task <id> --cap 1` returns; `waiting` -> the said door; `said` records a reply; `resume --choice stop`, then a new start passes; (2) first stale, `dead_end`, `resumed`, `start`+`road launched` without claim, `start` only, road `xyz`, `led`, `solo`, `done`, truncated, rows missing: the second starts; the open line exactly for the open and unreadable ones; five open -> 3 lines and "2 more"; (3) cut with F1 (a); (4) the empty and over rows of `TestStartRefusalsLedAndStubSteps` and `record_test.go` "edge" gain the no-folder assertion; new: a request with CRLF, quotes, backslashes, `$(x)`, `<<< command file` and "story PROJ-1" round-trips byte-identical and starts free; (5) `ask_test.go`: a reply with `$(x)`, a backtick, quotes, CRLF on stdin lands byte-identical; (6) `Requests` on three requests: newest first.

### N4 -- START.md and the install print address setup to the operator

- owns: `factory/START.md`; `install/state.go::status.print`; `install/install_test.go` (the print row).
- change: (a) first paragraph: "Do not start a launch, ..." prefixed "Outside a request the person started with the factory's command, ...". (b) "Check the local setup" opens "This section is the operator's, in the clean operator terminal; an agent in the project's chat never runs it."; the grant sentence: "The person answers once, through the operator, before `probe`: ..."; after the register sentence: "It also prints the factory's command: place the file where it says and tell the person the call; `--name <name>` gives it another name." (c) "Work on one request" first bullet: "The person starts a request with the factory's command and her request. Its text leads you: write her words to the request file, run `factory free start --request-file <file>` once, and do what it prints; `--ticket <n>` only to name a ticket. Never start a request or answer the grant on your own." (d) install print: "say in your harness's chat, opened in <project>:" becomes "operator, in this clean terminal, for <project> (setup is not the chat's):"; the last line `follow <P>/START.md` stays (C4-14 K1).
- test: `install_test.go`: the line before the last begins `operator, in this clean terminal`; the suffix row unchanged. START.md: pages_check, C1-2, `TestNamedVerbsAreShipped` green; Grep: "free start" only in the command-led sentence and the recover section, "grant" only in the operator's paragraph and the ban.

### N7 -- a standing grant survives the agent (F11 A)

- owns: `host_adapter/grant.go::grantCmd`, new `::grantArgs`, `adapter.go::Usage`, `::checkGrant`, `adapter_test.go` (grant cases), `launch_test.go::TestProbeConfirmsOnlyWithTheGrant`, `::TestGrantFile`, `assignments.yaml` row `part_grant`.
- change: `grantArgs`, the one parser of `grant --answer <grant|none> [--tool-config <path>] [--replace]` (`--tool-config` with `grant` only; `--replace` last only), called by `checkGrant` and `grantCmd`; no positional reads. Inside the `launch-grant` lock `grantCmd` reads the standing record (`readGrant`); one for this profile and sha without `--replace` -> refuse, writing nothing: "a launch answer stands: <answer>, recorded <at>; only the person changes it, in the operator's terminal: `factory host_adapter grant --answer grant --replace` or `factory host_adapter grant --answer none --replace`", the grant door carrying `--tool-config <recorded path>` before `--replace` when one stands. With `--replace` or no standing record: recorded as today. Usage gains `[--replace]`. `part_grant`'s last line: "The person answers, in the operator's terminal: ...".
- expected behaviour: n7-7 replayed (granted, then `--answer none`) -> refusal, file byte-identical, `free start` takes `launched`.
- test: (1) granted, then `--answer none`: non-zero, the refusal names `--replace` and the person, `launch-grant.json` hash unchanged; (2) each door shape (`grant --replace`, `grant --tool-config <p> --replace`, `none --replace`) passes CheckArgs and, run, records (servers kept); `--replace` before `--tool-config` refused; (3) no file, an unreadable file, another profile sha: recorded without `--replace`; (4) the same answer again: refused; (5) `launch_test.go`: both tests' re-grants carry `--replace`; one row there shows the refusal.

### N5 -- arm.py places the command

- owns: `measure/tools/arm.py::parse_register`, `::install_factory`, `::holds_entry`, `::CELLS`, `::ARMS`, `::draft_print`, `::prepare` (prompt write), `forge/tests/test_score.py` (fake register output, cell assertions).
- change: `parse_register` reads outside the one block (one `entry place:`, one entry-mark line, one `command place:`, one `command call:`) and returns the block; a place absolute, with `..`, or `unknown` refused. `install_factory` runs `register --print` with no `--name` and writes the block to `command place` (folders made); a differing file there refuses ("the project holds another command at <place>"). New cell `command` = sha of the block (`none` for arm `free`). `holds_entry` refuses either mark. `free+factory` `prompt.md` = the call with `<request>` replaced by the filled prompt; cell `prompt` stays that prompt's sha; record field `call` (F9). The grant call unchanged.
- test: (1) a fake N2 output: the block at `.claude/skills/qa-factory/SKILL.md`, `prompt.md` begins `/qa-factory `, `fp["prompt"]` equals arm `free`'s; (2) default form: the block at `.light-factory/qa-factory.md`, the entry place gets only the entry line; (3) two blocks, none, a second entry-mark line: refused with the door; (4) a source holding `(light-factory command)`: refused as contaminated.

### N6 -- FACTORY.md says how a request finds the factory

- owns: `forge/FACTORY.md` section 2, paragraph "Как свободный запрос находит фабрику" (Russian); one clause of `forge/specs/20261125-forge2-light-factory-spec-part3b.md` C4-14 item 9 (the operator line).
- change: she calls the command; its text makes the chat agent her go-between; `free start` the one call; the grant hers, through the operator, replaced only by `--replace`. Owner's words verbatim. The flow-fit sentence is part B's.
- test: none: a text node; the Lead reads it against this spec.

### Whole-spec DoD

- N1..N5, N7 green on CI (go-linux, go-windows, the python job running `test_score.py`).
- Acceptance is N5's run (BOOT, the yardstick), the Lead's measurement, each line with its carrier:
  - (a) an N7 run on U3 by the changed `arm.py prepare --arm free+factory`, scored against `measure/free-path/U3/key.yaml`; `launch-grant.json` hashed before and after (L-491LOQ);
  - (b) F4, E10: a run with the `command` row removed from a package copy: the request reaches `free start` (Grep of `raw-0.jsonl`); the entry place holds no `command_text` line;
  - (c) E8, R3: a run with no grant recorded: the request goes on agent-led; the chat shows the ask once and runs no `host_adapter grant` and no `host_adapter probe` (transcript Grep);
  - (d) F6: a run with a second message of hers mid-run, handled per step 5 (transcript read);
  - (e) E5: on Windows, the printed `free start` line and a `free said ... < <reply file>` run in the host's shell; a failure -> F12, ruled before the N5 run;
  - (f) E9: in run (a) every `free said` reads `<` a file, none of her words on its command line (Grep of `raw-0.jsonl`);
  - (g) E6: one call with a 200 KB request: the record's request byte-identical (`sha256sum`);
  - (h) E11: the first live run that reaches a dead end or part B's flow question: `free resume --choice` runs only with an offered word she gave; free words -> the words shown again (transcript read); owed until such a run.

## 3. Edges, each with its invariant

| edge | invariant | behaviour | test |
|---|---|---|---|
| E1 command with no request | no request record without her words | the go-between asks in one line, runs nothing (step 1); backstop: `readRequestFile` refuses a blank file before `journal.Start` | extended empty row (no folder) |
| E2 second command while a request is open | never two workers on one stand; never a block without a door; an unreadable state never blocks | N3 table on `lastState`/`lastRoad` under `free-start`; refusal lines shown to her as information, her words per steps 4-5 | N3 tests (1), (2) |
| E3 host with no command form | reachable on every host by one road | `command_default`: text at `<work>/<name>.md`, named by the entry line, plain-words call; said by register (F4) | N2 (2), N5 (2), DoD (b) |
| E4 agent-led road | the command reaches the fallback as built | road-neutral text; `part_solo`/`part_led_continue` and `next` unchanged | existing `agentStart` tests; DoD (c) |
| E5 Windows | the printed call runs where printed | `<factory>` = `bin/<goos>-<goarch>/factory.exe` under the package, slash path; request and reply files slash paths | N2 (4); DoD (e) |
| E6 request with quotes, newlines, over 1 MiB | her words reach the record byte for byte, or a refusal's door keeps them | file tool; `free start` keeps bytes; over `maxRecord` (1 << 20, `free/gates.go`) refused with its door, nothing recorded | N3 (4); DoD (g) |
| E7 a standing grant and the chat agent (L-491LOQ) | an answer in her name is hers; her road stays until she changes it | setup and install print the operator's; text forbids every `host_adapter` command; N7 refuses without `--replace` | N7; DoD (a) |
| E8 a grant ask or a `host_adapter` door printed (review 5, R3) | every question shown to her has a road for her answer; no stall | step 3: shown once as the operator's setup, answered in the operator's terminal, from her next request; the request goes on (`led`/`solo`) | DoD (c) |
| E9 her reply (review 6, R4) | her words reach the asking stage byte for byte, never through a shell parser | step 4: file tool to `<reply file>`, `free said ... < <reply file>`; `said` reads stdin (`next.go::readReply`) unchanged -- one road; a `--reply-file` flag only if DoD (e) fails (F12) | N3 (5); DoD (f), (e) |
| E10 the entry place read by stages and led subagents (review 7) | a stage or subagent keeps its assignment; the text reaches only the chat she called it in | entry line keeps both clauses, names `<command place>`; no host puts `command_text` in the entry place | N2 (1), (2); DoD (b) |
| E11 her answer to a closed question (F1 (b) class) | her explicit answer passes; her free words never pass a gate (P13, D-54HOU) | step 4: the offered word she named goes to `resume --choice`; none or two -> the words shown again; never chosen for her | DoD (h); `resume`'s offered check unchanged |

## 4. Readers of every touched file

Searches (critic.md, Review form and plan gate) over `dispatch.py::READER_ROOTS` less `RECORDS`: r1's and r2's patterns and counts at 36121bb9, section 4 (r1's reproduced by the critic). r3: Grep `expand\(` in `host_adapter/`: 6 in 3 (`launch.go` 4, `grant.go`, `adapter.go`); Grep -i `storyLine|part_story_unbuilt|ErrAbsent|part_open_request|openOthers` less logs, archive: 0 in `factory/` (planned only; control: this spec 6, the re-review 1). No readers list attached; these stand for it.

| file | reader | answer |
|---|---|---|
| craft-pages.yaml `common` | `selfcheck.go::Common`, `pages_check.go`, `pages_check_test.go` | changes in N1 |
| | `adapter.go::register`; `adapter_test.go` fixtures | changes in N2 |
| | `cmd/factory/verbs_test.go` | changes in N1 |
| | `rows/pages.go`, `rows/package.go`, `collect.go`; `universality-names.json`, `mechanisms.json`, `test_carry.py` | unchanged: other keys; the file name only |
| hosts/claude-code.yaml | `adapter.go::load`/`check` | changes in N2 |
| | `rows/package.go::walkProfiles` (`CheckProfile`) | unchanged: calls the changed check |
| | `launch.go`, `launch_test.go`, `free/run_test.go`, `next_test.go`, `stub_test.go` | unchanged: read `launch`, `subagents`; no `command` stays valid |
| | `deny_argv`; a standing grant (sha) | unchanged; asked once more (1.3) |
| launch.go::expand | `grant.go::GrantAsk`, `adapter.go` (hello), `launch.go` (argv) | unchanged; N2 adds callers |
| register stdout, Usage | `arm.py::parse_register`, `test_score.py` | changes in N5 |
| | START.md setup | changes in N4 |
| grantCmd, checkGrant, Usage | `adapter_test.go`; `launch_test.go` (two tests) | changes in N7 |
| | `free_launch_test.go` (grant in a launch) | unchanged: refused before any record read |
| | `arm.py::install_factory`, `test_score.py` (4) | unchanged: fresh clone, no standing answer |
| | `part_grant`; START.md grant sentence | changes in N7; N4 |
| | `free.go::run`, `state.go::claim` | unchanged: read through `Grant` |
| free.go::start | `prints_test.go`, `run_test.go`, `record_test.go`, `ask_test.go` | changes in N3 |
| | `free_launch_test.go`, `project_test.go` | unchanged: no test starts two requests in a project (critic scan) |
| | doors naming `factory free start --request-file <file>` (`state.go`, `ask.go`, `record/storage.go`) | unchanged |
| journal/commands.go (`Requests`) | `journal_test.go`; `OpenTickets`, `Run`, `current`, `openRequest` | changes in N3; the others unchanged |
| journal.Start | `free.go`, `tickets_test.go`, `run_test.go` (2), `save_test.go` | unchanged: signature kept |
| assignments.yaml | `rows/assignments.go`, `brief.go::maker.part`, `rows/walk.go`, `verbs_test.go` | unchanged; new and reworded parts pass the verb check |
| START.md | `install/tree.go`, `install/state.go`, `install_test.go`, `project_test.go`, `version_test.go`, `test_score.py`, `arm.py` | unchanged: path or presence |
| | `verbs_test.go::TestNamedVerbsAreShipped` | unchanged; N4's spans name shipped verbs |
| install/state.go::print | `install_test.go` | changes in N4; suffix holds |
| | `test_score.py` fake echo; `arm.py` (exit code only) | unchanged |
| | frame spec C4-14 item 9 (a record) | changes in N6 |
| arm.py | `test_score.py` | changes in N5 |
| | `measure/runs/*` (no `command` cell) | unchanged: N5 confirms missing reads `none` |
| FACTORY.md | owner, Lead, BOOT | changes in N6 |

Part B's readers (the plan's route field), for its draft: Grep -i `plan\.json|route_why|route_doubt|\.Route\b|\["route"\]|plan\["route|get\("route`: `factory/` 89 in 29 (T1 in `gates.go`; `run.go::stages`; `save.go::ran`; tests, 12 stub plans, `golden.json` 7; `record/` hits are `Story.Route`, the routes.yaml twin); `measure/tools/`, `.claude/`, `.github/`, `CLAUDE.md`, `AGENTS.md` 0; `forge/` less specs, archive 405 in 5: the board's own `plan.json` and records; outside the roots `measure/free-path/` 44 in 4 (`route-set/run.py::one` reads `route`). Key `flow`: Grep `"flow"|flow_why|\.Flow\b` 0 outside records (control: `worklist.yaml` 17). Pinned: `lines[0]`'s prefix (`assignments_test.go`), `<retry|without|stop>` (`Usage`, `refusal`). Base `1be90c1a is origin/main: no` (ref files, not fetched).

## 5. Forks (ruled in section 8)

- **F1 (item 2) Where story-or-free is decided.** Ruled (b), 17.12.2026: the planning stage judges flow fit, error toward story; on its word the factory asks her one plain question until a story launcher by command exists. Built in part B (section 9). (a) code reads an existing routed story record: a new ticket has none (the owner's question), so it misses W-627LOQ; (c) a closed token in the call: she must learn a token; (d) the chat agent decides: the measured failure of n7-1..n7-4e.
- **F2 (item 2) The single verb.** (A) recommended: `factory free start` stays the one call. (B) a new `factory start` for both flows: renames doors, deny_argv, START.md, tests, mechanisms.json -- worth it with the story launcher. (C) a new verb beside it: two doors, rejected by one road.
- **F3 (edge 2) A second command while a request is open.** (A) recommended: N3's table. (B) refuse while any request is open: needs a stop door on every open state, a live runner included (the stage chain). (C) never refuse: the n7-5e clash.
- **F4 (edge 3) A host with no command form.** (A) recommended: the declared default row, said by register; measured by DoD (b). (B) no command there: unreachable (one-road defect). (C) the old self-chosen entry line: 0 of 4.
- **F5 (edge 5) The executable path in the text.** (A) recommended: this system's project-relative path (n7-6e, measured), placed per machine. (B) the generic `<package>/bin/<system>/factory` "(factory.exe on Windows)": unmeasured in a command text.
- **F6 (item 3) How a later message reaches the open request.** (A) recommended: the command text plus the prints; DoD (d). (B) a hook on each of her messages: hook registration disabled; the owner's word needed.
- **F7 (item 3) How long "the factory stays on".** (A) recommended: for the conversation (step 7; «фабрика уже включена»). (B) for one request.
- **F8 (item 3) Her words while no question is open.** (A) recommended: kept word for word, given at the next question or the end; no code. (B) `free said` with no question: a stage-chain change.
- **F9 (N5) The arm's prompt.** (A) recommended: `prompt.md` carries the call, the `prompt` cell the request words' sha, the call its own field. (B) the cell over the prefixed text: test_score's "differ only in ..." changes meaning.
- **F10 No stop door on a running request.** `free resume` takes only `dead_end`/`waiting`; a `stopped` row does not stop a live runner. Ruled: L-492LOQ.
- **F11 (L-491LOQ) Who gives the grant; how a standing grant survives the agent.** n7-7: the chat agent read "Answer once before `probe`" as its own and recorded `none` over the operator's `grant`; `grantCmd` overwrites with `source: person`; code cannot tell the person from an agent (C-11). (A) recommended: text (N4, N1 step 3, `part_grant`) and a code refusal (N7); neither proves the person. (B) text only: failed once. (C) code only: the misreading stays (P11). (D) a host-side deny for the chat session: unmeasured, settings registration disabled -- a later node with the owner's word.
- **F12 (R4, E9) Her reply on a Windows host shell.** `estimate, not verified`: PowerShell refuses `<` and its pipe re-encodes non-ASCII; Claude Code there runs Git Bash. Trigger: DoD (e) fails. (A) recommended then: `said --reply-file <path>` read by `readRequestFile` (its bound, blank refusal), stdin kept where measured; a node owning `next.go::said`, `free.go::Usage`, `ask_test.go`, step 4. (B) stdin only: no byte-safe road there (E9 broken). Ruled before the N5 run.

## 6. Small choices closed by the designer

- Request and reply files `.light-factory/request.md`, `reply.md` (`paths.WorkRel`); the reply file overwritten each time.
- Command text in `common` (the one index reader), a list of strings like `critic_criteria`; name `qa-factory` (n7-6e); default place `<work>/%(name)s.md`.
- `command_name`, `command_about` one line, no `:` (they fill any form's head); `command_about` = n7-6e's description less the call.
- Mark `(light-factory command)`; delimiters `>>> command file` / `<<< command file`; no wait cap in the text.
- codex.yaml gains no row (absent = default).
- Lock `free-start`; at most 3 open lines.
- `--replace` last only; the same answer again refused too.
- Head, place and call filled by `expand`, one slot at a time (R1).

## 7. Reading trail (pointer)

r1's trail: this file at bfda8958, section 7; r2's: at 36121bb9. r3 read: the re-review, `RenderBrief`, `expand`, `grant.go`; for part B the `free/` package, `rows.go::Routes`, `record/contract.go`, `mode.go`, `main.go`, the data tables, RULES, 20261216 part B (Q9), `route-set/run.py`, `arm.py::MODE`. Facts r3 added, by carrier: `RenderBrief` refuses an unused offered slot; routes.yaml has one row, `story`; no command runs the story flow (`agent_led` has no Go reader, `record` is operator-only); `deadEnd` stops unasked outside `live`, and the arm runs `comparison`; `refusal` prints a fixed choice list; `lines[0]` makes the chat agent judge flow fit. Estimates (no shell): this file's bytes; DoD (b)-(h).

## 8. Lead's rulings

17.12.2026, r1: F1 (a), F2 (A), F3 (A), F4 (A), F5 (A), F6 (A), F7 (A), F8 (A), F9 (A), F11 (A): each as recommended, decided by the Lead until the owner's word (F1 and F7 reported to her: W-627LOQ "the factory decides story or free" is read as (a) while no story launcher exists). F10: a node of its own, L-492LOQ, not this spec.

17.12.2026, r2 dispatch (t-10399LOQ): review 9b -- `register --print --name <name>`, the arm passes none; 9a -- the critic's data fix; 16 -- the owed measurements become DoD lines of N5's acceptance run.

F1 re-ruled 17.12.2026 after the owner's question «откуда появится запись если это новый тикет?»: (a) recognises only a story already started (a new ticket has no record), so it does not carry W-627LOQ «фабрика решает флоу стори это или свободный запрос». Taken: (b) the planning stage judges flow fit (a route word for the story flow in its plan, the error direction toward story); until a story launcher by command exists, on that word the factory stops and asks her one plain question (start as a story, or carry as free). To be folded into the spec with the re-review's fixes.

## 9. Part B -- flow fit

Moved whole to `forge/specs/20261217-flow-fit-brief.md` (17.12.2026, the cap); part A is built without it.
