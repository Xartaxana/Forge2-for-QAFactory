# Spec: the person enters the factory by a command (W-627LOQ, L-490LOQ, L-491LOQ)

Designer draft, t-10397LOQ, 17.12.2026, for Lead acceptance. Brief: `forge/specs/20261217-entry-command-brief.md`; added input L-491LOQ (n7-7: the chat agent ran `grant --answer none` over the operator's grant; road `led`). Carrier: `measure/runs/20261217-n7-entry/notes.md`.

The owner's word W-627LOQ (forge/owner-words.yaml, kind `word`, scope `factory`), verbatim: «Первый вариант. Когда человек обращается к фабрике он идёт через команду, дальше фабрика решает флоу стори это или свободный запрос. Дальше, по ходу этапов человек уже не пишет команд а просто общается, но фабрика уже включена». Follow-up (brief): «Я думала если человек включает скилл командой, то агент уже просто запускает фабрику».

Manifest lines: `designer: forge/specs/20261217-entry-command-spec.md` (this draft, once accepted). `manifest-skip: carry -- a design node; no old-forge card carries it` (dispatch).

## 1. Frame

### 1.1 What changes, in one paragraph

One command text (data, English, host-neutral) and its host form (a host-profile row); `register --print` prints the command file beside the entry line, the operator or arm.py places both. Her call makes the chat agent write the request to a file, run `free start` once and stay her go-between on the road it prints. `free start` stays the one call and reads two states (an open request with a live worker; a story record for the ticket). Entry line and START.md name the command for her and address setup to the operator; `grant` stops replacing a standing answer silently (F11). The stage chain is unchanged.

### 1.2 Invariants touched (factory/RULES.md lines and the frame spec section 1) and how each is kept

| invariant | where kept | change check in DoD |
|---|---|---|
| Contracts: parsed stdout carries nothing else | N2 prints a delimited block; N5 parses it | N5 fixture copied from an N2 golden |
| Contracts: every required field has a producer | N1 text, N2 form; N5 reads | N1+N2 one PR, N5 after |
| Refusals and doors: the door is usable by the refused party | N3 names `free wait`/`said`/`resume --choice stop`; N7 names `--replace` and the person | N3, N7 tests: each door passes CheckArgs |
| Contracts: a move for every state of the other side | N3 table | N3 tests walk `free/state.go::stateKinds`, stale, unreadable |
| Refusals and doors: a ban holds regardless of state; her explicit answer passes it (P13) | N7 `--replace` | N7 tests |
| Universality: a default is declared in data and said | N2 absent `command` -> declared default, printed | N2 test (2) |
| Universality: project differs / free agent | 1.4 | critic walks 1.4 |
| Delivery: printed paths project-relative, `/`, one resolver | N2 via `paths.Rel` / `paths.WorkRel` | N2 test (3), go-windows |
| Text shown to a person: one question form; free answer verbatim to the asking stage | step 4 passes her reply whole; step 3 shows a grant ask to her | N1 test (3) |
| Contracts: no phrase-list detector | N3 reads states only | N3 test (3) |
| One action, one way: one reader per fact | `selfcheck.go::Common` via `ReadIndex`; `adapter.go::load`; journal request list + `state.go::lookup`; `grant.go::readGrant` | builder names the reader reused |
| Writing code: stdlib Go, data JSON; new subcommand registered | none added (F2 A); N7 adds a flag | existing CI |
| Changing the factory: invariants named in the commit | each node's commit names its rows here | builder report |
| Frame axes 8, 9, 10 (host table; answers verbatim; English) | 1.3 | N2; N1; C1-2 |

### 1.3 Variety walk (frame spec section 1)

axis 1: none -- no command or language of the project is read. axis 2: none. axis 3: none. axis 4: none. axis 5: none -- the request is the person's words, read verbatim. axis 6: none -- no result destination changes. axis 7: none -- the stand is untouched; N3 only stops a second worker from sharing it. axis 8: held by table -- the host row's `command` field (claude-code measured in n7-6e); an absent or unknown value takes the declared default (F4), said by register --print, never a refusal; the grant stays per profile and sha (unchanged). axis 9: held by role -- her reply goes verbatim through `free said` to the asking stage (unchanged). axis 10: held by key -- package text English; her request keeps her language. axis 11: none. axis 12: none. axis 13: none.

### 1.4 `project differs:` and `free agent:`

- `project differs:` command name `qa-factory`: a project holding one of that name -- arm.py refuses to overwrite (N5); by hand, the person's word (placed under another name; the text does not depend on it). Command place: host-row data; elsewhere by the person's word, where the operator places it. Request file, grant file: `n/a -- package-internal`. The 1 MiB bound: the record's; her content is kept by the refusal's door "put the long text in a file of the project and name it" (`free.go::readRequestFile`). Executable path: F5.
- `free agent:` worse than a free agent? No: alone it found U-D1 only (n7-1..n7-4e), code-started stages U-D1 and U-D3 (n7-6e); without her call the agent stays a free agent. Outside a flow: the free request's stages where code starts them, the same stages agent-led elsewhere -- one text for all roads (E4).

### 1.5 Owners and classes of the checks this spec adds or alters

| check | owner | class |
|---|---|---|
| pages_check: four new keys non-empty; no delimiter line, no line ending with a mark in `command_text` | data (code) | shape |
| adapter.go: host row `command` shape (`head` closed set, `call` holds `<request>`) | data (code) | shape |
| register --print: executable outside the project; `Store.Check` (existing acts) | data (code) | shape |
| free start: live worker or owed answer elsewhere | data (code), state | presence |
| free start: story record for the ticket | data (code), state | xref |
| grant: standing answer replaced only with `--replace` (F11 A) | intent (the person); code holds the door | safety (P13) |
| arm.py parse and placement | data (code) | shape |
| go-between conduct | judgment: the chat agent, accepted by W-627LOQ (intent) | judgment (P27), no code check (detector rule) |

### 1.6 Direction of error (existing functions take a more consequential role)

- Story or free (`free start`, opener -> decider). Code reads only states: a story record whose route is `story` for the session's or named ticket. The permissible error is a story read as free **only when said**: the request runs with the free request's gates and she reads one line naming the story record and that its gates did not run. Free read as story is never produced by code (no word of the request is read). The meaning judgment stays a role's (F1).
- Second start (`free start`, opener -> guard). A false "open" blocks her new request; a false "closed" puts two workers on one stand (n7-5e: the stand was reset under a running stage). Open counts only a live worker (`running` on road `launched`, beat fresh) or an owed answer (`waiting`); every refusal names a door that ends the block (F3). A record it cannot read never blocks: it is named in one line with `free status --task <id>`, and the new request starts.
- Grant (`host_adapter grant`, recorder -> guard of a standing answer). Code cannot tell the person from an agent (C-11: authority is the file's alone; `InLaunch` is no authentication; the chat agent runs in the operator's environment). The permissible error is one more step for the person: replacing her standing answer needs `--replace`, and the refusal says only she changes it. The forbidden error is an agent's answer standing in her name: `none` silently downgrades the road (n7-7: `led`), `grant` silently gives launched agents tools she did not give (a permission escalation, the worse side).
- Adversarial inputs: a request whose words say "story", "free said", a command line, the delimiter `<<< command file` or the entry mark; exactly 1 MiB and 1 MiB + 1 byte; CRLF, quotes, backslashes, `$(...)`; another request's stages.jsonl truncated mid-row; a stale beat; a story record of an earlier build without a route (storage.go refuses it: read as no story); `grant --answer none` and `grant --answer grant` over a standing answer, the same answer again, an answer for a changed profile sha (no standing answer then: recorded as today).

## 2. Nodes (builder cards)

Order: N1+N2 one PR; then N3, N4, N7 in parallel (disjoint owns; START.md only in N4); then N5; then N6. Each factory commit names its rows of 1.2.

### N1 -- the command text as data

- owns: `factory/data/craft-pages.yaml` (`common`), `factory/tools/pages_check/selfcheck.go::Common`, `factory/tools/pages_check/pages_check.go` (the common non-empty loop and the two new shape checks), `factory/tools/pages_check/pages_check_test.go`, `factory/tools/pages_check/selfcheck_test.go` where it builds a Common.
- change: `common` gains `command_name` (`qa-factory`), `command_about` ("The light test factory installed in this project: the person calls it with her request, and it runs the request in stages."), `command_text`, `command_call_plain` (`%(name)s: <request>`); `entry_line` is rewritten. Placeholders, substituted only by N2: `<package>`, `<factory>` (the executable), `<request file>`, `<call>`.
- `command_text` (English, host-neutral; the builder may tighten words, never add a road-specific verb):
  1. "Write the request -- the words after the command -- word for word to `<request file>` with your file-writing tool, never through a shell command line. If the command carries no request, ask the person in one line what the factory should do, and wait for her answer."
  2. "From the project root run `<factory> free start --request-file <request file>` once, and do what it prints until the request ends."
  3. "While the request is open you are the person's go-between: you do no testing, no project edit and no stand reset beyond what a print of the factory tells you to do. The factory's setup is the operator's and the person's: never run `host_adapter grant` or `host_adapter probe` yourself; a print asking for the grant is a question for the person -- show it to her as in step 4." (F11)
  4. "When a print shows a question for the person, end your turn with it word for word; her next message is her reply: pass it whole with the `free said` command the print names, whatever it says."
  5. "Her message while no question is open: if she asks where things stand, answer from `<factory> free status --task <id>`; otherwise tell her in one line that the running stages take her words at their next question or at the end, keep them word for word, and give them to her answer then."
  6. "When the request ends, answer her from what the factory recorded: the verdict, each defect with its file, what stayed unchecked, and the paths."
  7. "A new testing request of hers in this conversation goes the same way, from step 1." (F7)
- `entry_line` (ends with the mark; host-neutral): "QA factory installed here: the person starts it with `<call>`; do not start it on your own. While a request she started is open in this conversation, follow the command's text and what the factory prints. Setup and recovery are the operator's: `<package>/START.md`. If the package is absent, ignore this line. (light-factory entry)"
- expected behaviour: `pages_check` fails on an empty new key, on a `command_text` line equal to `>>> command file` or `<<< command file`, and on a `command_text` line ending with `(light-factory entry)` or `(light-factory command)`.
- test (strongest first): (1) pages_check on the shipped package passes, and on a copy whose `command_text` holds the line `<<< command file` fails naming the key; (2) a copy with an empty `command_name` fails naming it; (3) the shipped `command_text` names `free start` and `free said` and names neither `free wait` nor `free next` (road-neutral, E4).

### N2 -- the host form and register --print

- owns: `factory/data/hosts/claude-code.yaml`, `factory/tools/host_adapter/adapter.go::profile`, `::check`, `::register`, `factory/tools/host_adapter/adapter_test.go`. `factory/data/hosts/codex.yaml`: unchanged (absent row = default).
- change: claude-code.yaml gains `"command": {"place": ".claude/skills/%(name)s/SKILL.md", "head": "front_matter", "call": "/%(name)s <request>", "status": "measured: n7-6e, 17.12.2026"}`. `head`, a closed set read only in adapter.go: `front_matter` (`---`, `name: <name>`, `description: <about>`, `---`, blank line) or `none`. Absent `command` = the declared default: place `entry_place`, head `none`, call `common.command_call_plain`, said by register --print.
- register --print output (stdout, the shape arm.py parses; the first three lines as today):
  ```
  hooks: UNPROVEN; registration unavailable until independently proved; profile registration place: <p>
  entry place: <entry place>
  <entry line, <call> and <package> substituted, ending (light-factory entry)>
  command place: <place, %(name)s substituted>
  command call: <call>
  command form: <head> | default: this host has no measured command form; the text goes into the entry place after the entry line and the call is plain words
  >>> command file
  <head, then command_text with <factory> and <request file> substituted, then the line (light-factory command)>
  <<< command file
  ```
- `<factory>` = `paths.Rel(s.Project, <running executable, EvalSymlinks>)` (slash form; `factory.exe` by its own name on Windows); `<request file>` = `paths.WorkRel(s.Project, s.Work, "request.md")`; every text passes `s.Check`; an executable outside the project refuses like the package today.
- test: (1) register --print on a fixture install with the claude-code row: stdout split by the delimiters gives exactly one block; the block begins with the front matter `name: qa-factory`, holds `free start --request-file .light-factory/request.md` and ends with `(light-factory command)`; outside the block exactly one line ends with `(light-factory entry)` and holds `/qa-factory <request>`; (2) with the codex row: the `command form: default` line, `command place:` equal to the entry place, call `qa-factory: <request>`, no front matter; (3) on go-windows: the `<factory>` path ends `factory.exe` and holds no backslash; (4) a profile with `head: "yaml"` fails the profile check as a package defect naming the file.

### N3 -- free start reads the two states

- owns: `factory/tools/free/free.go::start` (a helper keeps it under the function bound), new `factory/tools/free/entry.go` (`openOthers`, `storyLine`), `factory/data/assignments.yaml` (two new parts), `factory/tools/free/entry_test.go`, `factory/tools/free/prints_test.go` (the print table).
- change, before `journal.Start` (so a refusal writes nothing):
  1. open requests: list this project's requests through the journal's one request list (`factory/tools/journal/tickets.go`; the builder names the function it reuses) and read each with `lookup` + `readRows` + `where`:

  | other request's state (`where`) | move |
  |---|---|
  | `running`, road `launched`, beat fresh | refuse: "request <id> is running on this stand; wait for it: `factory free wait --task <id> --cap 600`, or stop it at its next question with `factory free resume --task <id> --choice stop`" |
  | `waiting` (an answer owed) | refuse: "request <id> waits for the person's answer: `factory free said --task <id> --question <n>`, or end it: `factory free resume --task <id> --choice stop`" |
  | `running` stale (door `part_runner_stopped`) | start; one line `part_open_request`: "request <id> is still open (<word>): `factory free status --task <id>`" |
  | `dead_end` | start; the same line |
  | road `led` or `solo` in progress | start; the same line |
  | `done`, `stopped` | nothing |
  | unreadable rows or record | start; the line with "could not be read" |

  2. story signal: for the ticket `SessionTicket` returns (the session's or `--ticket`), when `record.Load(s, ticket)` returns a record whose route is `story`, print `part_story_unbuilt` after the ticket line: "ticket <t> holds a story record; this build runs no story flow, so this request runs as a free request with the free request's checks, not the story's stops and gates." A Load error reads as no story record; a ticket the factory numbers itself is not loaded.
- expected behaviour: a refusal leaves no request id, no record folder and no journal row; the new parts go through `maker.part`.
- test: (1) two requests in a fixture project: the first `running` on `launched` with a fresh beat -> the second start exits non-zero with the wait door, and `.light-factory/free/` holds one folder; the same with `waiting` -> the said door; (2) the first stale, `dead_end`, `led`, `solo`, `done`, truncated: the second starts, and stdout carries the open line exactly for the four open ones and the unreadable one; (3) a ticket with a story record (made by `record start --story <t> --route story`) prints the story line, and a request saying "story PROJ-1" with no record prints none.

### N4 -- START.md names the command and addresses setup to the operator

- owns: `factory/START.md`; tests reading its text (`factory/tools/install/install_test.go` reads only presence: unchanged; the builder confirms by Grep).
- change: (a) first paragraph: "Do not start a launch, run project commands, ..." is prefixed "Outside a request the person started with the factory's command, ...". (b) "Check the local setup" opens "This section is the operator's, in the clean operator terminal; an agent in the project's chat never runs it."; the grant sentence becomes "The person answers once, through the operator, before `probe`: ..."; after the register sentence: "It also prints the factory's command: place the file where it says (on a host with no command form, after the entry line) and tell the person the call." (c) "Work on one request" first bullet: "The person starts a request with the factory's command and her request. Its text leads you: write her words to the request file, run `factory free start --request-file <file>` once, and do what it prints; `--ticket <n>` only to name a ticket. Never start a request or answer the grant on your own." The rest unchanged.
- test: none: a text node. Check: pages_check and C1-2 green; Grep of START.md: "free start" only in the command-led sentence and the recover section, "grant" only in the operator's paragraph and the ban.

### N7 -- a standing grant survives the agent (F11 option A; dropped if the Lead takes B or C)

- owns: `factory/tools/host_adapter/grant.go::grantCmd`, `factory/tools/host_adapter/adapter.go::Usage`, `::checkGrant`, `factory/tools/host_adapter/adapter_test.go` (grant cases), `factory/data/assignments.yaml` row `part_grant` (its "To answer" line names the person), `forge/tests/test_score.py` only if its fake grant call changes (it does not: arm.py grants a fresh install).
- change: inside its `launch-grant` lock `grantCmd` reads the standing record through `readGrant`; one standing for this profile and sha without `--replace` -> refuse, writing nothing: "a launch answer stands: <answer>, recorded <at>; only the person changes it: `factory host_adapter grant --answer <grant|none> --replace` in the operator's terminal". With `--replace` or no standing record (absent, unreadable, other profile or sha): recorded as today. Usage gains `[--replace]`. `part_grant`'s last line: "The person answers, in the operator's terminal: ...".
- expected behaviour: n7-7 replayed (granted, then `--answer none`) -> refusal, file byte-identical, `free start` takes road `launched`.
- test: (1) granted, then `--answer none` without `--replace`: exit non-zero, the refusal names `--replace` and the person, `launch-grant.json` byte-identical (hash before and after); (2) the same with `--replace`: recorded `none`; (3) no file, or a file for another profile sha: recorded without `--replace`; (4) the refusal's door passes `CheckArgs`.

### N5 -- arm.py places the command

- owns: `measure/tools/arm.py::parse_register`, `::install_factory`, `::holds_entry`, `::CELLS`, `::ARMS`, `::draft_print`, `::prepare` (prompt write), `forge/tests/test_score.py` (the fake register output and the cell assertions).
- change: `parse_register` reads outside the one block (one `entry place:`, one line ending the entry mark, one `command place:`, one `command call:`) and returns the block; a place absolute, with `..`, or `unknown` is refused. `install_factory` writes the block to `command place` (folders made), or after the entry line when it equals the entry place; a differing file there refuses ("the project holds another command at <place>"). New cell `command` = sha of the block (`none` for arm `free`). `holds_entry` refuses either mark. `free+factory` `prompt.md` = the call with `<request>` replaced by the filled prompt; cell `prompt` stays the filled prompt's sha; record field `call` (F9). The grant call is unchanged (a fresh clone has no standing answer).
- test: (1) prepare with a fake register output in the N2 shape: the block lands at `.claude/skills/qa-factory/SKILL.md`, `prompt.md` begins `/qa-factory `, `fp["prompt"]` equals the arm `free`'s; (2) a fake output with the default form: the block follows the entry line in the entry place; (3) two blocks, no block, a second line ending with the entry mark: refused with the door; (4) a source holding `(light-factory command)` is refused as contaminated.

### N6 -- FACTORY.md says how a request finds the factory

- owns: `forge/FACTORY.md` section 2, paragraph "Как свободный запрос находит фабрику" (the Lead's document, Russian).
- change: she calls the command; its text makes the chat agent her go-between; `free start` stays the one call; the grant is hers, through the operator, replaced only by `--replace`. Owner's words verbatim.
- test: none: a text node; the Lead reads it against this spec.

### Whole-spec DoD

- N1..N5, N7 green on CI (go-linux, go-windows, the python job running `forge/tests/test_score.py`).
- Acceptance is a run (BOOT, the yardstick): an N7 run on U3 prepared by the changed `arm.py prepare --arm free+factory`, scored against `measure/free-path/U3/key.yaml`, `launch-grant.json` hashed before and after (L-491LOQ); the Lead's measurement.

## 3. Edges (brief section 4 and L-491LOQ), each with its invariant

| edge | invariant | behaviour | test |
|---|---|---|---|
| E1 command with no request | no request record exists without her words | the go-between asks her in one line and runs nothing (step 1); code backstop: `readRequestFile` refuses an empty or blank file before `journal.Start` (existing), so no record is made | the existing free start test on an empty file; the N3 builder adds the no-folder assertion if absent |
| E2 second command while a request is open | never two workers on one stand; never a block without a door | N3 table; the go-between shows her the refusal's choice | N3 tests (1), (2) |
| E3 host with no command form | the factory is reachable on every host by one road | declared default: the same text in the entry place, called by plain words; said by register --print (F4) | N2 test (2), N5 test (2) |
| E4 agent-led road (launch not confirmed) | the command reaches the fallback as built | the text is road-neutral ("do what it prints"); `free start` prints `part_solo`/`part_led_continue` and `next` leads, unchanged; step 3 lets the agent do exactly the briefs a print hands it (solo) or give them to subagents (led) | N1 test (3); the existing `agentStart` tests unchanged |
| E5 Windows | the printed call runs on the machine it was printed on | `<factory>` is the running `factory.exe`'s project-relative slash path; the request file a slash path | N2 test (3) on go-windows; whether the host's shell on Windows runs a slash path starting `.light-factory/`: estimate, not verified -- the Lead runs the printed line in the host's shell on Windows |
| E6 request with quotes, newlines, over 1 MiB | her words reach the record byte for byte, or a refusal names a door that keeps them | written by the agent's file tool, never a shell line; `free start` keeps the bytes (UTF-8, no NUL, `Store.Check`); over `maxRecord` (1 << 20, `free/gates.go`) refused with the door "put the long text in a file of the project and name it", nothing recorded; whether the host passes a large call argument whole: estimate, not verified -- the Lead measures one call of 200 KB | N3 adds: a request with CRLF, quotes, backslashes, `$(x)` and the line `<<< command file` round-trips byte-identical into the record; 1 << 20 bytes accepted, one more refused with no folder |
| E7 a standing grant and the chat agent (L-491LOQ) | an answer in the person's name is hers; the road she granted stays until she changes it | text: START.md setup is the operator's, the command text forbids the agent `grant`/`probe` and makes a printed grant ask a question for her; code: N7 refuses a replacement without `--replace` | N7 tests (1)-(4); the DoD run hashes the grant file |

## 4. Readers of every touched file

Readers search (critic.md, Review form and plan gate): Grep, case-insensitive, pattern `entry_line|EntryLine|register --print|free start|install_factory|parse_register|holds_entry|ENTRY_MARK|light-factory entry|claude-code\.yaml|START\.md`, over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`: `factory/` 57 hits in 26 files; `forge/` less specs, owner-words, worklist and archive 8 hits in 2 files (FACTORY.md 1, tests/test_score.py 7); `forge/archive/` 164 hits in 64 files (history drafts and reviews: no live reader, unchanged); `measure/tools/` 15 hits in 1 file (arm.py); `.claude/` 0 hits (positive control: `description` in `.claude/`, 10 files); `.github/` 0 hits; `CLAUDE.md`, `AGENTS.md` 0 hits. A second Grep `craft-pages` added `factory/tools/collect/collect.go`, `factory/tools/rows/pages.go`, `factory/tools/rows/package.go`, `forge/universality-names.json`, `forge/mechanisms.json`, `forge/tests/test_carry.py`. A third Grep `grant --answer|host_adapter grant` over `factory/`, `measure/tools/`, `forge/tests/`, `forge/tools/`, `.claude/`, `.github/`: 15 hits in 10 files (START.md 1, free_launch_test.go 1, assignments.yaml 1, claude-code.yaml 1, adapter.go 1, adapter_test.go 1, launch_test.go 3, record/storage.go 1, test_score.py 4, arm.py 1). The Lead attached no readers list to the brief; these searches stand for it.

| file | reader | answer |
|---|---|---|
| craft-pages.yaml `common` | `pages_check/selfcheck.go::Common` (strict decode) | changes in N1 |
| | `pages_check/pages_check.go` non-empty loop | changes in N1 |
| | `host_adapter/adapter.go::register` (`EntryLine`) | changes in N2 |
| | `rows/pages.go`, `rows/package.go`, `collect/collect.go` | unchanged: other keys through the same index; the strict decode lives in `Common`, changed in N1 |
| | `adapter_test.go` fixtures `{"common":{"entry_line":...}}` | changes in N2 (fixtures gain the new keys where register runs) |
| | `pages_check_test.go` | changes in N1 |
| | `forge/universality-names.json`, `forge/mechanisms.json`, `forge/tests/test_carry.py` | unchanged: they name the file, not the common keys (Grep `entry_line` in them: 0 hits, above) |
| hosts/claude-code.yaml | `adapter.go::load`/`check` (strict decode) | changes in N2 |
| | `rows/package.go::walkProfiles` via `CheckProfile` | unchanged: calls the changed check |
| | `host_adapter/launch.go`, `launch_test.go`, `free/run_test.go`, `next_test.go`, `stub_test.go` | unchanged: read `launch`, `subagents`; a test profile without `command` stays valid (absent = default) |
| | `deny_argv` (stages denied `free start`, `grant`) | unchanged |
| adapter.go::register stdout | `measure/tools/arm.py::parse_register` | changes in N5 |
| | `forge/tests/test_score.py` (fake register, `LINE`) | changes in N5 |
| | START.md "Check the local setup" | changes in N4 |
| adapter.go::Usage, `checkGrant`; grant.go::grantCmd | `adapter_test.go`, `launch_test.go` (3), `cmd/factory/free_launch_test.go` | changes in N7 for grant-over-grant cases; a test that grants once on a fresh fixture is unchanged (the builder runs them) |
| | `measure/tools/arm.py::install_factory` (grant on a fresh clone), `forge/tests/test_score.py` (4) | unchanged: no standing answer on a fresh clone |
| | `assignments.yaml::part_grant`, START.md grant sentence | changes in N7 and N4 |
| | `free.go::run` ("the grant changed since the last run"), `free/state.go::claim` (`grant_sha256`) | unchanged: they read through `Grant` |
| | `record/storage.go` (1 hit, a door text) | unchanged |
| free.go::start (prints, refusals) | `free/prints_test.go`, `cmd/factory/free_launch_test.go`, `cmd/factory/project_test.go` | changes in N3 (print table); others unchanged unless they start two requests in one project (the builder runs them) |
| | doors naming `factory free start --request-file <file>` in `free/state.go::refusal`, `::lookup`, `free/ask.go` (2), `record/storage.go` | unchanged: the verb keeps its name |
| | `host_adapter/grant.go::GrantAsk` comment | unchanged |
| assignments.yaml | `rows/assignments.go` (one reader), `free/brief.go::maker.part`, `rows/walk.go` (requires the `free` row) | unchanged readers; two parts added in N3, `part_grant` reworded in N7 |
| START.md | `install/tree.go` (presence), `install/state.go` (prints its path), `install_test.go`, `cmd/factory/project_test.go`, `verbs_test.go`, `version_test.go`, `forge/tests/test_score.py` (fake install echo), `measure/tools/arm.py` (refusal text) | unchanged: they read the path or presence, not the text (the N4 builder confirms by Grep for a quoted sentence) |
| | the entry line (N1) points to it for setup | consistent by N1 + N4 |
| arm.py | `forge/tests/test_score.py` | changes in N5 |
| | `measure/runs/*` records (fingerprints `entry_line`, no `command`) | unchanged: old records keep their cells; the N5 builder confirms a missing `command` reads `none` where collect reads prepare.json |
| FACTORY.md | owner, Lead, BOOT pointer | changes in N6 |

## 5. Forks (questions with a recommendation)

- **F1 (item 2) Where story-or-free is decided.** (a) recommended: code reads states only -- a story record (route `story`) for the request's ticket -- and otherwise runs free; the meaning judgment (goal and scope match a whole flow) stays with the free row's existing first line (the agent says the fit in one chat line and asks her) until the story flow is built (W-550CZK); a story read as free is said, never silent. (b) the planner judges flow fit with a new plan field: a stage-chain change, excluded by the brief. (c) a closed token in the call (`/qa-factory story <ticket>`): code-readable, but she must learn a token. (d) the chat agent decides before `free start`: reintroduces the agent choosing, the measured failure of n7-1..n7-4e. Cost of covering the story side now: a story launcher, out of scope.
- **F2 (item 2) The single verb.** (A) recommended: `factory free start` stays the command's one call and holds the decision; no rename, no new subcommand; the stages' deny list and six doors unchanged. (B) a new top-level `factory start` with `free start` taken out of the table: one door, a name fit for both flows; costs the rename in the doors, deny_argv, START.md, tests, and a mechanisms.json row -- worth it in the node that builds the story launcher. (C) a new verb beside `free start`: two doors, rejected by one road.
- **F3 (edge 2) A second command while a request is open.** (A) recommended: N3's table -- refuse only on a live worker or an owed answer, each with its door; otherwise start and name the older request. (B) refuse while any request is open: needs a stop door on every open state, including a live runner (the stage chain). (C) never refuse: the n7-5e clash.
- **F4 (edge 3) A host with no command form.** (A) recommended: the declared default (the same text in the entry place, a plain-words call), said by register --print; unmeasured -- measurement owed: one N7 run on claude-code with the `command` row removed from a copy of the package. (B) no command on such hosts: the factory unreachable there (one-road defect). (C) the old self-chosen entry line there: measured 0 of 4.
- **F5 (edge 5) The executable path in the text.** (A) recommended: the running executable's concrete project-relative path, as in n7-6e (measured), placed per machine by the operator. (B) the generic `<package>/bin/<system>/factory` "(factory.exe on Windows)": machine-neutral but unmeasured in a command text; a project sharing the placed file across systems needs it.
- **F6 (item 3) How a later message reaches the open request.** (A) recommended: the command text in the conversation plus the factory's prints (n7-6e: followed through four waits; a mid-run message of hers is not measured -- measurement owed: an N7 run with a second message). (B) a hook printing the open request and its door on each of her messages: hook registration is disabled; the owner's word is needed to open it.
- **F7 (item 3) How long "the factory stays on".** (A) recommended: for the conversation -- a new testing request she writes there goes through `free start` without a new command (step 7; «фабрика уже включена»). (B) for the one request; the next needs the command again.
- **F8 (item 3) Her words while no question is open.** (A) recommended: the go-between keeps them word for word and gives them at the next question or the end; no code. (B) a `free said --task <id>` with no question recording her words for the next stage: a stage-chain change (briefs), a later node.
- **F9 (N5) The arm's prompt.** (A) recommended: `prompt.md` carries the call prefix, the `prompt` cell stays the sha of the request words (equal across arms), the call kept as its own field. (B) the cell over the prefixed text: the arms differ in `prompt`, and test_score's "differ only in ..." assertion changes meaning.
- **F10 (found, outside this node's reach) No stop door on a running request.** `free resume` accepts only `dead_end` and `waiting`; a `stopped` row does not stop a live runner (`state.go::appendRow` checks only the last `running` claim). RULES (Identity and evidence: every state has a sanctioned way out; Refusals and doors: "a person's 'delete it and start again' still reaches a command that executes it"). (A) recommended: a node of its own (runner + resume), opened by the Lead, since the runner is the stage chain this brief excludes. (B) leave it: the go-between says her stop takes effect at the next question.
- **F11 (L-491LOQ) Who gives the grant, and how a standing grant survives the agent.** Measured: n7-7, the chat agent read START.md's "Answer once before `probe`: ..." as addressed to itself and recorded `none` over the operator's `grant`; `grantCmd` overwrites any standing record and always writes `source: person` (grant.go), and code cannot tell the person from an agent in the operator's environment (C-11). Who: the person, through the operator's terminal; never an agent, launched or chat (stages are already denied `grant` by `deny_argv`). Direction of the permissible error: an extra step for her (a refusal she passes with `--replace`) is permitted; an agent's answer standing in her name is not (`none`: the road silently downgraded; `grant`: tools given to launched agents without her consent, the worse side). (A) recommended: both -- text (N4: setup addressed to the operator; N1 step 3: the agent never runs `grant`/`probe` and shows a printed grant ask to her; `part_grant` names the person) and a code refusal (N7: a standing answer for this profile and sha is replaced only with `--replace`). Text alone failed once (n7-7); the refusal alone is passable by an agent that adds `--replace`, but its words stop the move the agent made in n7-7 and send it to her; neither proves the person (no authentication exists). (B) text only: no code; rests on the agent reading the text, measured to fail with the old text. (C) code only: the next agent meets the refusal after reading START.md as its own, a friction turn (P11) with the same misreading left in the text. (D) a host-side deny of `host_adapter grant` for the chat session (a settings or command-form permission line): unmeasured, and settings registration is disabled -- a later node with the owner's word.

## 6. Small choices closed by the designer

- Request file `.light-factory/request.md` via `paths.WorkRel`; `free start` copies it into the record at once.
- Command text in `craft-pages.yaml` `common` (the one index reader), not a new file; name `qa-factory` (n7-6e).
- The placed file's own mark `(light-factory command)`; delimiters `>>> command file` / `<<< command file`.
- No wait cap in the command text; the prints name it.
- codex.yaml gains no `command` row (absent = declared default).
- The install print "follow START.md" stays (the operator's setup page).
- N7's door is a flag `--replace`; the same answer again is refused too (`at` never rewritten silently).

## 7. Reading trail

Read: the brief; the Lead's L-491LOQ message (n7-7); `measure/runs/20261217-n7-entry/notes.md`; `/home/user/mybooks-runs/n7-6e-kept/SKILL.md`; a Grep of `/home/user/mybooks-runs/n7-6e/free+factory/harness/raw-0.jsonl` for `free (start|wait|...)` (start once, `free wait` with caps 120 and 540); `factory/RULES.md` whole; `forge/BOOT.md`; `forge/FACTORY.md` sections 1-2; `factory/START.md`; `factory/data/craft-pages.yaml` (`entry_line`); `factory/data/hosts/claude-code.yaml`, `codex.yaml`; `factory/data/routes.yaml`, `launches.yaml`, `assignments.yaml` (story rows, `agent_led`, the free parts, `part_grant`, the `free` row); `factory/tools/free/free.go` whole, `state.go::where`, `::runnable`, `::refusal`, `::appendRow`, `::claim`, `ask.go::askingStage`, `::saidQuestion`, `gates.go::maxRecord`; `factory/tools/local/caller.go`; `local/json.go::DecodeJSON` (strict); `factory/tools/host_adapter/adapter.go::profile`, `::load`, `::check`, `::register`; `host_adapter/grant.go::Record`, `::readGrant`, `::grantAsk`, `::grantCmd`; `pages_check/selfcheck.go::Common`, `pages_check.go` common loop; `rows/package.go::walkProfiles`; `record/storage.go::Init`, `::Load`, `::openFile`; `paths/paths.go::Rel`, `::WorkRel`; `install/state.go` print; `cmd/factory/main.go`, `project.go::launchedFree`, `::operatorProject`, `::adapter`; `measure/tools/arm.py` `install_factory`, `parse_register`, `holds_entry`, `prepare`, `ARMS`, `CELLS`; `forge/tests/test_score.py` register fakes; `forge/ci-jobs.json` (`go-windows` built, runner windows-latest); `forge/owner-words.yaml` W-627LOQ (kind `word`, scope `factory`); frame spec `forge/specs/20261125-forge2-light-factory-spec.md` section 1 variety walk; `forge/tools/dispatch.py::READER_ROOTS`, `RECORDS`.

Facts the designer added, each with its carrier: no story launcher in `factory/` (Grep `run_stage` in `factory/`: RULES.md and knowledge-keys.yaml only; `agent_led` in `factory/tools`: one comment in `rows/assignments.go`); stages are denied `free start` and `host_adapter grant` (`claude-code.yaml` `deny_argv`); a `stopped` row does not stop a live runner (`state.go::appendRow` reads only the last `running` claim); `grantCmd` writes over any standing record with `source: person` (`grant.go`); the free row's first line says "This build runs no flow" (`assignments.yaml`); `maxRecord = 1 << 20` (`free/gates.go`). Estimates, not verified (no shell in this role): the Windows host shell running a `.light-factory/...` slash path; the host passing a large call argument whole; the host keeping an invoked command's text in context across later messages -- the Lead measures each as named in sections 3 and 5.

## 8. Lead's rulings (17.12.2026)

F1 (a), F2 (A), F3 (A), F4 (A), F5 (A), F6 (A), F7 (A), F8 (A), F9 (A), F11 (A): each as recommended, decided by the Lead until the owner's word (F1 and F7 reported to her: W-627LOQ "the factory decides story or free" is read as (a) while no story launcher exists). F10: a node of its own, work-list record, not this spec.
