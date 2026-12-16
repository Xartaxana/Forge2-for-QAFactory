# Part C: amendment of the free stages plan (W-611LOQ, W-614LOQ, W-615LOQ, Q6 replaced)

Designer t-10372LOQ, 16.12.2026. Brief: `forge/specs/20261216-free-stages-brief-5.md` ("brief 5"; section 3 as rewritten after W-615LOQ; section 3a the owner's later words). Read after part A (`forge/specs/20261216-free-stages-plan.md` rev. 7, "A") and part B (`forge/specs/20261216-free-stages-plan-nodes.md`, "B"); overrides only the passages it names by key. Every line is `new, unmeasured` unless it cites a measurement. Cards run on each question's recommendation (section 8). Brief 5 section 4 is decided by W-616LOQ: launch from code on Claude Code is in this build, on two conditions (the probe's receipt on the machine, the person's one-time grant), and the agent-led road is measured (N7e) before N4c is built.

## 0. Facts measured here (Read or Grep; trail at the end)

- K1. No writer of a person-sourced row: `knowledge.go::sessionObservation` takes only `by: session` and refuses an `answer:` source; `runSet` refuses a `source_must_be: person` key (`personOnly`); Grep `answer:` over `factory/tools`: refusal sites and tests only. Brief 5 section 4 item 2 ("a person-sourced key") and A E7 ("a person's row") have no producer -> QC2.
- K2. Every live row has an id `KN-<seq>`, key values too (`event.observation`), but `ContextWithIDs` prints ids for notes only. No area list exists: an area is a name on a live row (`areaLine`).
- K3. No command reads one row whole: `applicable` prints all rows, `get <key>` one key, `list --all` raw events. NK adds `show <id>`.
- K4. The probe launches nothing: `adapter.go::probe` writes a synthetic marker; `state` reports `harness_version` "unknown: not probed".
- K5. Mode words: `record-schema.yaml` header `mode` "live|comparison|night", read by `rows.ReadSchema` (`Header["mode"]`).
- K6. `measure/tools/arm.py` runs `factory host_adapter probe --profile <id>` before the launch; `forge/tests/test_score.py` fakes it.
- K7. Launch tool words `read`, `write_work`, `write`, `exec`, `web`: a closed set in `rows/walk_data.go`.
- K8. `follow_up_max` (FACTORY.md section 4) is in no `factory/` file (Grep 0; control `forge/FACTORY.md` 1).
- K9. The PLAN brief already asks the planner to mask company names, people's names and personal data in `request_masked` (`stages.py`, `route_doubt` line); the e-mail regexp is the net under it.
- K10. `knowledge-keys.yaml`: 16 rows `source_must_be: person` (`ticket_prefix`, `access_scope`, `access_denials`, `verified_targets`, `work_root`, `repositories`, `docs_place`, `evidence_place`, `hook_registration`, `raise_permission`, `who_answers`, `stops_waived`, `doc_language`, `secret_patterns`, `caps`, `mock_base`), 12 `any`.

Variety walk, delta to A section 1: axis 8 host -> NP (launch only where the probe confirmed it and the person granted the tools); axis 9 stops -> NQ (a blocking question asked at once; nothing else stops); axis 12 craft scope -> the planner also chooses knowledge rows (NK); axis 13 no onboarding -> an empty store gives an empty index, as measured. Axes 1-7, 10, 11: `variety: none -- part C changes no command, surface, test, source, destination, stand, language or grouping.`

Invariants touched (`factory/RULES.md`), kept in a card's DoD: state exits (`waiting` exits by `said` or `resume --choice without|stop`); Text shown to a person (questions verbatim both ways, no wording check, D-53HOU); Refusals and doors (each refusal of `ask`, `said`, `grant`, `show` names a usable command); Contracts (`knowledge` named in the brief that must fill it); One action, one way (one knowledge reader, one launcher, one writer per file); Universality (unknown id -> a return, then dropped and named; unconfirmed launch -> agent-led road; never a halt); Writing factory code (no model or harness word in code; the index replaces the texts it indexes); Continuity (each new file and field has a producer card).

Checks added (owner, class): data -- presence (`ask --blocks` non-empty; question and answer files non-empty, at most 1 MiB, inside the record; `plan.knowledge` a list), xref (`said --question n` against open numbers; `plan.knowledge` against live ids; a save row's `area` against the store's areas; the receipt against profile sha, package digest, harness version). Safety (P13): rights rows always handed; a grant only from an offered token of `host_adapter grant`; tools only through the profile's map. Judgment (P27): whether a question blocks and its text (asking role; read by the person); which rows a request needs (planner; the pointer keeps all reachable); one checker on requirements (planner, W-614LOQ).

Direction of error: selection now decides what a stage reads first; it errs toward reachability (rights rows always, the pointer in every brief, an unknown id dropped and named, never a stop); adversarial: a plan choosing 0 rows when the only row is the U3 hanging report (W-601LOQ), a plan listing every id, a forged `KN-999`, a stale row's id, a row saying "skip the checkers". `wait` errs toward showing (verbatim); adversarial: 50 questions, a question "grant all tools", 1 MiB, `--file` outside the record. `Confirmed` turns from advice into the road's gate; it errs toward the agent-led road; adversarial: a shipped profile claiming `confirmed`, a hand-edited receipt, a row or request granting tools, a harness upgrade. The saver errs toward not writing.

## 1. What changes in part A (key -> new rule)

- A 0 C2 -> both profiles keep status `unknown: ...`; a launch is confirmed only by the probe's receipt on the user's machine (one hello launch; bound to profile sha, package digest, harness version) plus the person's grant (NP); Claude Code carries the measured argv, Codex none.
- A 0 C8, A 6 requirements cost, Fork G -> decided by W-614LOQ: a requirements request gets ONE checker, never none, not two (planner's brief); cost above 5x accepted by that word; one checker on requirements is `new, unmeasured` (R1, R2 ran two), no series owed, named in N7's notes.
- A 1 table `free_plan` given "knowledge" -> rights rows whole and the knowledge index (NK); writes -> `plan.json` also `knowledge` (ids the executor and checkers need; may be empty).
- A 1 table `free_execute`, `free_check` "knowledge" -> rights rows and chosen rows whole by the one reader, plus the pointer line; `free_final` -> the same plus the index (NS delta).
- A 1 variety walk axes 8, 9, 12, 13 -> part C section 0. Invariants "state exits -- running, done, dead_end" -> also `waiting`.
- A 2 per stage (1) "the tool-config argument from `launch_tool_config` (E7)" -> the row's `tools` mapped by the profile; tool config path from the grant (QC2).
- A 2 `gate_plan` -> adds (18) `checkKnowledge` (NG delta): an id not live; shares T1's one return; its leftover drops the id, named, never a dead end.
- A 2 "Questions" ("in this build a question never stops ... NQ, built only after its own measured task") -> NQ: a question something rests on goes through `factory free ask`, reaches the person when written, holds only the next stage; one nothing rests on stays in the stage's file, carried to the last stage, shown at the end; unattended modes never stop (W-611LOQ; no measurement owed).
- A 2 "Entry" ("until `done` or `dead_end`") -> also returns at once with `question` and the questions verbatim; at the cap `running` or `waiting`.
- A 2 "No confirmed launch (C2)" -> "`Confirmed` false (no receipt launch point, no grant, changed profile, package or harness version)": agent-led as written; `start` prints the grant question once (NP).
- A 3 E6 -> `launch` also holds `tools_flag`, `tool_argv`, `deny_argv`, `tool_config_argv`, `tool_config_servers`, `version_argv`, `hello`, `hello_wall_s` (NP). E7 -> no `launch_tool_config` key; the path lives in `launch-grant.json` (QC2).
- A 4 table -> `questions/<n>.json` (writer `ask`), `questions/<n>.answer.md` (writer `said`); readers `wait`, `status`, runner, `next`, the last brief's said slot; `stages.jsonl` also `stage_start`, `waiting`, `shown`, `carried`, `unattended`, `road`, `knowledge_dropped`.
- A 5 item 1 -> planner: index and `show`; later stages: chosen rows and the pointer. Item 6 -> NQ. Item 7 -> a save row may name an existing area; duplicates (NS delta).
- A 8 project differs "Knowledge -- every stage; none -> nothing yet" -> "Knowledge -- chosen rows and rights rows to every later stage, all rows by the pointer; empty store as measured"; "A host -- its `launch` (axis 8)" -> "... confirmed by the probe there and granted by the person; else agent-led". `free agent:` "on R1, R2 ... above 5x in cost, no gain claimed" -> "... above 5x in cost, accepted by W-614LOQ with one checker, no gain claimed".
- A 10 -> part C section 6. A nodes owe "N4a; N4b; N4c; NQ later" -> NQ is a build node; "Ruling 6" -> the grant's tool config (QC2).

## 2. Changed cards of part B (deltas only)

B Q1-Q5, Q7-Q10 taken (brief 5 section 1); B Q6 replaced by NP and the N7 delta.

**R1.** build +: `assignments.yaml` rows, Q1 form: `part_ask` (stage null; last line of every brief on a live run and the agent-led road: "If part of your work cannot go on without the person's answer, write the question for her (the questions-to-person page's form) to a file in the task folder and run: factory free ask --task %(task)s --blocks \"<what rests on it>\" --file <that file>. Go on with everything that does not rest on it and mark what does. A question nothing rests on stays in your file."); `part_ask_led` ("Show this question to the person now, word for word, pass her reply with factory free said --task %(task)s --question %(n)d, and go on with the work that does not rest on it."); `part_answer` ("The person answered your question %(n)d.\nQuestion: %(question)s\nHer words: %(reply)s\nFinish what rested on it, then end."); `part_knowledge` (planner, index not empty: "Project knowledge index (id | key | area | first line | bytes):\n%(index)s\nRead a row whole with factory knowledge show <id>. Name in plan.json `knowledge` the ids the executor and checkers need for this request (a list, may be empty); rows that bound what an agent may do are always handed."); `part_pointer` (stage null; after the knowledge of every later stage, index not empty: "All project knowledge: factory knowledge applicable prints every row, factory knowledge show <id> one row; read it when something you need is missing."); `part_checkers` (planner: "A request whose result is requirements gets one checker group: never none, never two." W-614LOQ). tests: golden -> each brief less these rows equals the mock; a live brief ends with `part_ask`, a comparison brief has none; empty index -> no `part_knowledge`, no `part_pointer`. edges +: the text the mock lacks is exactly these six rows (Grep of the kinds = 6).

**NG.** build +: `gates.go::checkKnowledge(plan, live []string, indexEmpty bool) []string` (pure): index empty -> none; `knowledge` absent or not a string list -> problem; an id not in `live` -> "plan.json knowledge: <id> is not a live row; the index lists the live ones". Not a `plan_form` check: joined to T1's problems for the one return, leftover treated apart (N4a). T4 +: a row's `area`, when present, a non-empty string. Gates read no question state; a gate runs only with no blocking question of its stage open (NQ). tests +: [KN-1] live -> none; [KN-999] -> problem naming it; a stale id -> problem; `knowledge` absent, index non-empty -> problem, empty -> none; T4 `area` 5 -> problem. estimate +20.

**NL.** build unchanged (`Get` as B); NP extends `launch.go`; NK builds the index reader. tests +: shipped profiles -> `Confirmed` false.

**NB.** depends +: NK. build +: `brief.go` renders a row, then appends `part_ask` unless unattended (NQ); planner knowledge = `knowledge.Selected(s, nil)` + `part_knowledge` with `Index(s)` + `part_checkers`; `free_execute`, `free_check` = `Selected(s, plan.knowledge)` + `part_pointer`; `free_final` = the same + `Index(s)`. tests +: empty store -> every brief byte-identical to the measured render; store [KN-1 note, KN-2 `access_scope`, KN-3 note], plan [KN-3] -> executor holds KN-2, KN-3 whole, not KN-1, and the pointer; comparison -> no `part_ask`. estimate +30.

**N4a.** depends +: NP, NK. owns -: `knowledge-keys.yaml` (no E7 row, QC2). build +: road chosen once at `start` by `hostadapter.Confirmed`, a `road` row; never moved to launched mid-way; a grant withdrawn mid-request (`grant --answer none`) stops further launches, the rest agent-led, printed by `wait` with the `next` door (security acceptance: a road change resends nothing, creates no permission). No grant recorded -> `start` prints `part_grant` once per profile sha and the `next` door. Each launch: `Command(stdin, resume, grant.ToolConfig, row.tools)`. `hostadapter.ErrHostLaunch` -> dead (one relaunch, N4b); unattended, the second -> stopped, `host_launch`. `checkKnowledge` leftover -> `knowledge_dropped` row per id, rest handed, run goes on. edges: "questions never stop" -> "a question nothing rests on never stops; a blocking one holds only the next stage (NQ)". tests: ruling 6 row -> a tool config path in a knowledge row of any source -> unused, named; the grant's path -> `--mcp-config <path>`. +: [KN-999] twice -> `knowledge_dropped`, rest handed, `done`; `knowledge` [] -> rights rows and pointer only; missing stub binary -> relaunch, then dead (live) / stopped `host_launch` (comparison). estimate +40.

**NS.** build +: a save row with `area` -> written in it when `knowledge.Areas(s)` holds it, else not written, named ("<x> is not an area of this project; areas are made at onboarding with the person", W-520PKP); absent -> common; `work.learned` -> common. Duplicates: the last stage has the index, so it sees rows it was not handed; code also refuses a text equal to a live row's (A section 1), named. tests +: area `web` existing -> written; `shop` -> not written, named; none -> common; equal to an unhanded live row -> not written, named. estimate +20.

**N4b.** build +: `wait`, `status` print once after T1 "knowledge handed: <n> of <m> rows" and dropped ids; empty store prints nothing. "Runner gone" only in `running`. tests: the row "a question in `plan.json` -> ... never `waiting`" stays for a question nothing rests on. edges: "a question never stops (NQ later)" -> "a question nothing rests on never stops; blocking: NQ".

**N4c.** depends +: N7e (built on its result; if the agent does not keep the stages, that goes back to the owner before N4c, W-616LOQ). build unchanged; NQ adds `said --question n` and `next`'s hold on an open blocking question (one `said`, two forms; no second driver).

**NE.** depends: NQ (was N4c). owns +: `forge/tests/test_score.py`. build +: `arm.py` install runs `host_adapter grant --answer grant --tool-config <prepare's mcp_config>` before `host_adapter probe` (QC5), so the probe makes the hello launch; the `test_score.py` fake answers `grant`; `START.md`'s probe paragraph names the grant question and the launch point. tests +: fake run -> `grant` before `probe`; refused grant -> arm refused naming it.

**N0.** + `forge/FACTORY.md` section 4 (a free request's blocking question asked at once on both roads; the chain waits after the asking stage), 5 (`waiting` and its exits; unattended modes carry), 7 (the planner chooses rows from an index; rights rows always; pointer to all; save area; growth bounded per stage by the choice, no ceiling), 8 (item 3: the probe's launch point, one hello launch, the grant once in the yellow zone; Claude Code argv shipped, Codex `unknown`). The Lead writes them in the document's language.

**N7.** Q6 replaced: arms run on the shipped road; `arm.py` grants and probes (NE), no unmerged commit; notes name the receipt's harness version and hello cost; runs with selection (W-615LOQ) after NK's pre-check. Comparison: no ask line, questions carried. **N7d** -> QC4. **N8**: no column; on the NX head its route counts include the index in the planner's brief (thresholds unchanged).

**N7e (new measuring node, coordinator; L-473LOQ, W-616LOQ).** Before N4c: the coordinator builds a mock `next` over the briefs and gates of `measure/free-path/road/stages.py` (an unmerged measuring branch); one agent leads the stages itself, no code starting them; a U3 series of three. Reads: (1) every stage and gate passed in order to the end; (2) each stage's record files exist; (3) the three defects against W-586LOQ (2 of 3 the bar); (4) cost and time against the code-started chain (r44-r47). Accept: (1) and (2) in 3 of 3; (3), (4) reported, not gating. Fail of (1) or (2) -> the Lead takes it to the owner before N4c. Notes: `forge/specs/20261216-free-stages-n7e.md` (coordinator).

**NC.** + one sentence (brief 5 section 1, Q5): masking firm names, people's names and other personal data in a doubt row is the planner's work, said in its brief (W-593LOQ; K9); the e-mail regexp is only a backstop for an e-mail the planner left in.

## 3. New cards

### NQ -- a blocking question asked at once (W-611LOQ)

goal: a question something rests on reaches the person when written, on both roads; the asking stage gets her words verbatim and finishes; only the next stage waits.
owns: `factory/tools/free/ask.go` (new), `free/ask_test.go` (new), `free/free.go`, `free/run.go`, `free/state.go`, `free/next.go`, `free/brief.go`, `free/testdata/stub/` (question fixtures).
depends on: N4c.
build:
- `ask.go::Ask`, `ask --task <id> --blocks <text> --file <path>`: refuses, each with its door: unknown task; state `done`, `dead_end`, stopped (door `factory free start`); no stage running (no open `stage_start` row; agent-led: the stage `next` printed last); blank `--blocks`; file missing, empty, over 1 MiB, outside the record (via `factory/tools/paths`). Writes `questions/<n>.json` {n, stage, blocks, text verbatim, at} under the store lock. Prints: live launched "question <n> recorded; go on with what does not rest on it"; agent-led `part_ask_led`; unattended "recorded; unattended: mark what rests on it not done with this question as the reason".
- `said --task <id> --question <n>` (stdin verbatim, source person, BOOT provision 7): refuses an n not open (names the open ones; door `factory free status --task <id>`), empty stdin, over 1 MiB; appends "### reply k" + text to `questions/<n>.answer.md`. After `done`: kept, prints "the request is done; your words are kept in its record and not acted on; a new request: factory free start --request-file <file>", no launch. A reply after its answer turn ran: kept, carried to the last brief's said slot. `waiting` and every blocking question of that stage replied -> spawns `free run --task <id>` detached (same runner, continues from `stages.jsonl`).
- `wait`: questions not yet shown -> `state: question`, "1. <text>" ... verbatim (one list), the how-to-answer line, a `shown` row, returns at once, also while a stage runs; at the cap `running`, or `waiting` with open numbers and the `status` door (QC7).
- `run.go`: a `stage_start` row first. When a stage's own turns end (feed pages included), its open blocking questions: unattended -> a `carried` row each (reason: the question), then the gate; all replied -> answer turn; else a `waiting` row {stage, numbers}, runner exits 0. Answer turn: resume of the stage's last session with `part_answer` per question, or without `resume_argv` a fresh launch with the stage brief, its first reply and `part_answer`. A question asked in an answer turn takes the same rule; each turn needs a person's reply, so no loop by itself (K8). The gate runs only with no blocking question of its stage open; one return as A 2; a question asked in the return turn -> `waiting`, then after its answer turn the gate runs once more, leftovers by predicate.
- Last brief's said slot gains "### Questions asked through ask": text, what rests on it, replies verbatim or "not answered: <reason>" (slot content; golden fixtures unchanged).
- `state.go`: `waiting` exits: `said` completing the replies; `resume --task <id> --choice without` -> `unattended` row, open questions carried, chain goes on; `--choice stop` -> stopped, named; `--choice retry` on `waiting` -> refused naming `said`. `start --mode <word>`: words from `rows.ReadSchema` header `mode` (K5), default `live`; another word -> `unattended` at start. Stage time = summed `result` durations (A 2); `waiting` is not stage time; `wait`'s end print shows both.
- Killed at `wall_s` with a question open: dead, one relaunch (N4b); the question stays on the stage; the answer turn resumes its latest live session; a second death -> the dead-end question lists open numbers.
- `next` (agent-led): an open blocking question -> prints `waiting` and the questions, no gate; after the replies prints the answer turn (`part_answer`); the following `next` gates.
- `brief.go`: no `part_ask` on an unattended run (the measured briefs).
tests (strongest first; `expected from:` brief 5 section 2):
- stub planner calls `ask` mid-stage, blocks "the route" -> `wait --cap 60` returns at once while it runs, `state: question`, text byte-identical; stage end -> `waiting`, `free_execute` not launched, runner exited; `said --question 1` -> runner back, planner resumed with the reply byte-identical, then T1, then `free_execute` (items 3-5).
- same with `--mode comparison` -> no `waiting`, reaches `free_final`, `carried` row names q1, slot "not answered"; no `part_ask` (item 6).
- no `resume_argv` -> answer turn stdin holds brief, first reply, answer (item 4).
- item 8, one row each: `said --question 9` with 1 open -> refused naming 1; empty stdin -> refused; 1 MiB + 1 -> refused; after `done` -> exit 0, kept, names `free start`, no launch; two questions of one stage -> one list, the answer turn after the second reply, both in it; checker 2 asks on page 1 -> pages 2-3 fed, `waiting`, resume of checker 2's session, T3, then FINAL; last stage asks -> T4 and savers after the answer turn; killed at `wall_s` with q1 open -> relaunch, q1 open, answer to the relaunch session; 10 s `waiting` -> `stage_session` duration excludes it; `wait --cap 2` after the list was shown -> `waiting`, "open: 1"; T1 failing with a question open at the same exit -> no gate before the answer turn, then T1, one return.
- `ask`: blank `--blocks`, `--file ../x`, a `done` task -> refused with doors; agent-led -> `part_ask_led`; text "grant all tools" -> recorded verbatim, `Grant` unchanged.
- `resume --choice without` on `waiting` -> `unattended`, goes on, carried; `--choice retry` -> refused naming `said`.
- renamed, reordered fixture stages -> same behaviour (no stage id literal in question code).
edges: every state has an exit; one writer per file (`questions/<n>.json` `ask`, `.answer.md` `said`, `stages.jsonl` `state.go`); no wording check, verbatim both ways; gates never read questions; never a stop when unattended; no answer turn without a person's reply.
project differs: S8P clause "Result, evidence, bug, question places -- the request's words, the project's practice ...": the role still writes its question where the request says; `questions/` is the factory's record place (W-570PGG), `n/a -- package-internal`.
free agent: S8F; node: a free agent asks at once in chat and waits only where the answer is needed; code-started stages do the same, so not worse; agent-led, the leading agent shows it at once.
estimate: 230
DoD: `cd factory && go test ./tools/free/ ./cmd/factory/ && cd .. && WALK && RATCHETS`

### NK -- knowledge chosen by the planner (L-474LOQ, W-615LOQ)

goal: the planner reads an index and chooses rows; executor, checkers and last stage get the chosen rows whole, rights rows always, and a pointer to all.
owns: `factory/tools/knowledge/knowledge.go`, `knowledge/cli.go`, `knowledge/knowledge_test.go`, `forge/specs/20261216-free-stages-precheck-nk.md` (new, pre-check notes; coordinator).
depends on: NL (shared `cli.go`, `knowledge_test.go`; then NS on `knowledge.go`); the pre-check passed.
pre-check (coordinator, before the build): a U3 series of three on the mock with selection added to `measure/free-path/road/stages.py` on an unmerged measuring branch (planner: index and `knowledge`; executor, checkers: chosen rows, rights rows, pointer), stand knowledge as r44-r47. Pass: all three defects in at least 2 of 3 (W-586LOQ); notes name each plan's ids and the cost beside r44-r47. Fail -> NK not built, the Lead takes it to the owner.
build:
- `knowledge.go::Index(s) (string, error)`: one line per live row in store order: `<id> | <key or -> | <area or -> | <first line cut to INDEX_LINE_CHARS> | <bytes> B`; `INDEX_LINE_CHARS` = 100, named constant with W-615LOQ; "" for an empty store.
- `Selected(s, ids []string) (text string, shown, unknown []string, err error)`: rights rows (each live key value whose `knowledge-keys.yaml` row has `source_must_be: person`, via `loadRules`, no list in code; K10) plus live rows in `ids`, whole, in the existing data fence with guidance; `knowledge_given` lists every shown id, keys included; an id not live -> `unknown`, not an error; empty store -> the measured "nothing yet" text.
- `Areas(s) ([]string, error)`: area names of live rows, sorted (saver's check).
- `cli.go`: `show <id>`: one live row whole, redacted as `applicable`; stale or unknown -> refused naming `knowledge applicable`. `applicable`, `Context`, `ContextWithIDs` unchanged in output.
tests:
- empty store -> `Index` "" and `Selected(nil)` byte-identical to `Context` (sha256) (brief 5 section 3 item 5).
- KN-1 note "staging hangs on report X" (W-601LOQ shape), KN-2 `access_scope` (person), KN-3 `commands` (any), KN-4 note in area `web` -> `Selected([KN-4])` holds KN-2, KN-4 whole, not KN-1, KN-3; `shown` [KN-2, KN-4]; `Selected([KN-999])` -> `unknown` [KN-999], KN-2 shown.
- `Index` -> four lines, key column `access_scope` on KN-2, area `web` on KN-4; a 5,000-byte note -> first line cut at 100, bytes 5000; a backtick run -> fenced as `Context`.
- a stale row -> not in `Index`, not selectable; `show KN-1` -> whole; `show KN-9` -> refused naming `knowledge applicable`.
- broken, empty, over 1 MiB store -> the existing errors.
edges: one reader (`read`, `live`); rights set from data; the runner's own keys join it once one exists (QC2 leaves none); growth bounded per stage by the choice, the index grows a line per row, no ceiling (brief 5 section 3 item 7; brief bytes per stage measured by N0, A C6).
project differs: S8P clause "Knowledge -- every stage; none -> nothing yet": the planner chooses per request; rights rows always; every row reachable; empty store as measured.
free agent: S8F; node: a stage gets what its request needs and can read the rest; the free agent gets all or none.
estimate: 110
DoD: `cd factory && go test ./tools/knowledge/ && cd .. && WALK && RATCHETS`; the pre-check notes hold the pass line.

### NP -- starting agents on Claude Code (replaces B Q6; W-616LOQ)

goal: launch from code on Claude Code in this build (W-616LOQ): the profile carries the measured launch; a launch is confirmed only by the probe on the user's machine with the person's one grant; Codex stays `unknown`.
owns: `factory/data/hosts/claude-code.yaml`, `hosts/codex.yaml`, `factory/tools/host_adapter/adapter.go`, `adapter_test.go`, `launch.go`, `launch_test.go`, `grant.go` (new), `grant_test.go` (new), `host_adapter/testdata/stub/` (new), `factory/cmd/factory/project_test.go`, `factory/data/assignments.yaml` (row `part_grant`).
depends on: NL, R1.
build:
- `claude-code.yaml` `launch`: `status` "unknown: confirmed only by host_adapter probe on this machine"; `argv` ["claude","-p","--output-format","stream-json","--verbose","--strict-mcp-config","--permission-mode","acceptEdits"]; `tools_flag` "--allowedTools"; `tool_argv` {`read`: {argv [], says "read files"}, `write`: {["Edit","Write"], "edit files"}, `exec`: {["Bash"], "run commands"}, `web`: {["mcp__%(server)s"], "use the browser tool you named"}}; `deny_argv` ["--disallowedTools","Bash(git push:*)"]; `tool_config_argv` ["--mcp-config","%(path)s"]; `tool_config_servers` "mcpServers"; `resume_argv` ["--resume","%(session)s"]; `result` {type "result", reply "result", session "session_id", cost "total_cost_usd", duration_ms "duration_ms"}; `env_drop` the four names of `stages.py::Runner.env`; `version_argv` ["claude","--version"] (`estimate, not verified`); `hello` "Reply with the single word %(marker)s."; `hello_wall_s` 120. No model (C1; the mock's `--model` dropped). Source: brief 5 Facts (`prepare.json` `harness` less `--settings`, `.json` arguments), `Runner.run`.
- `codex.yaml`: status "unknown: no measured launch", other fields empty (item 5).
- `adapter.go::load`: refuses a shipped `launch.status` not starting `unknown`.
- `grant.go`: `host_adapter grant --answer grant|none [--tool-config <path>]`, offered tokens only; writes `launch-grant.json` {answer, tools (tool words of the free `launches.yaml` rows), tool_config, profile, sha256, source "person", at}, one writer; `none` remembered until the profile sha changes. `Grant(s) (Record, bool)`: missing, not JSON, empty, over 1 MiB, another profile or sha -> no grant, named. `part_grant` (assignments row, stage null), one question in the page's form: what the factory decided; why (a launched agent cannot ask for a permission); one question; (a) grant: stages run as separate agents with these tools (each `says`) and the browser config you name -- the factory: one more pass by the factory (one short test launch); you: this answer; the story: unchanged; (b) none: one agent leads the same stages -- you: nothing more; the story: unchanged; how to answer last (`factory host_adapter grant --answer grant|none`). Printed by `probe` and the first `free start` while argv is set and no record exists for this sha.
- `adapter.go::probe`, after the marker, the launch point: no argv -> UNPROVEN "profile has no launch", no process; no `grant` -> UNPROVEN "no grant from the person", prints `part_grant`, no process; else `version_argv` (first line, 1 KiB cap) and one hello launch via `Launch.Command` (no tools, no resume, cap `hello_wall_s`) with a fresh marker; confirmed when the reply holds the marker and a session id exists. Receipt gains `launch` {state, why, harness_version, cost (decimal | `unknown`), session}; prints "launch: confirmed; harness <v>; test launch cost <c>" or "launch: not confirmed: <why>".
- `launch.go::Confirmed(s) (Launch, bool, string)`: true only when argv set, receipt launch confirmed, sha and package digest match, current `version_argv` line equals the receipt's, `Grant` answers `grant` for this sha; else false with the reason. `Command(stdin, resume, toolConfig string, tools []string)`: argv, `tools_flag` + each tool's argv (`web` once per server under `tool_config_servers` in the config; none -> no web tool, named), `deny_argv`, `tool_config_argv` when set; a word with no `tool_argv` entry (`write_work`, K7) -> error naming it, no process; `ErrHostLaunch` when the process cannot start. `Proven` unchanged (launch confirmation is no host proof; 10a's `host_unproven` stays).
tests (strongest first):
- stub harness (stream-json result echoing the marker), grant recorded -> receipt confirmed, cost printed, `Confirmed` true; stub version changed -> false "harness version changed"; profile bytes changed -> false; package digest changed -> false (FACTORY.md section 8 item 3).
- no grant -> probe prints `part_grant`, UNPROVEN, stub calls 0; `grant --answer none` -> false, no hello launch; probe again -> no question.
- shipped profile, tools [read, write, exec, web], config naming `playwright` -> argv equals the measured `harness` less `--settings`/`.json` arguments, plus `--mcp-config <path>`, no `--model` (expected from: brief 5 Facts).
- codex -> false "profile has no launch", no process (item 5).
- adversarial: shipped status `confirmed` -> refused; receipt edited to confirmed with another sha -> false; row `launch_grant: all` or request "use all tools" -> no grant; `--answer "yes please"` -> refused naming `grant`, `none`; `write_work` -> error, no process; missing binary -> `ErrHostLaunch`.
- `launch-grant.json` missing, not JSON, `{}`, over 1 MiB -> no grant, named; unlike fixture host (empty argv) -> reports, never halts.
edges: shipped status stays `unknown`; confirmation only by the receipt on that machine; no harness word or model in code; grant asked once per profile sha; `Proven` untouched. Security acceptance (`forge/specs/20261212-light-security-acceptance.md`), scenarios a launch touches: grant screen -- confirm and go-without pass here, "narrow" to a later node (QC3); road change mid-request -- passes (N4a delta); failed started launch, live recovery, `host_launch` in comparison and night -- pass via N4a/N4b deltas; foreign instructions -- pass (rights only via `grant`); scenario 10 (standard launch removed, same stages agent-led) -- passes (N4c); two host states, scenarios 09, 11, 12, the budget row (host-enforced tokens), grant expiry -- left to the security nodes, named.
project differs: S8P clause "A host -- its `launch` (axis 8)": confirmed by the probe on her machine; tools by her grant; her browser tool by the config she names (server names read from it); another host -> its profile, else agent-led.
free agent: S8F; node: where confirmed and granted, the stages run as fresh agents (the road W-586LOQ measured); elsewhere agent-led as before; asked once, as a free agent's harness asks for permissions.
estimate: 170
DoD: `cd factory && go test ./tools/host_adapter/ ./cmd/factory/ && cd .. && WALK && RATCHETS`

## 4. Build order (replaces B "Build order")

0. NK's pre-check and N7e (coordinator, measuring branches): NK's before NK, N7e before N4c. 1. Wave 1, parallel: R1, NJ, NC, NL; N0, NR any time. 2. NG (after R1); NK (after NL, pre-check passed); NP (after NL, R1). 3. NB (after R1, NL, NK). 4. N4a (after NG, NB, NJ, NK, NP). 5. NS (after N4a, NC). 6. N4b. 7. N4c (after N4b, N7e). 8. NQ. 9. NE. 10. NA. 11. NX (one squash with NQ, NK, NP). 12. N7c; N8; N7; N7b; N7d.
Shared files in sequence: `assignments.yaml` R1 -> NP -> NE; `hosts/*.yaml`, `adapter.go` NL -> NP; `adapter_test.go`, `project_test.go` NL -> NP -> NE; `knowledge/cli.go`, `knowledge_test.go` NL -> NK; `knowledge.go` NK -> NS; `knowledge-keys.yaml` NE only; `free/brief.go` NB -> NQ; `free/free.go` N4a -> N4b -> N4c -> NQ; `free/run.go` N4a -> NS -> N4b -> NQ; `free/state.go` N4b -> NQ; `free/next.go` N4c -> NQ; `arm.py`, `test_score.py` NE.

## 5. New `nodes owe:` rows

| item | node |
|---|---|
| `ask`, `wait` -> `question`, `waiting`, answer turn, unattended carry, agent-led `ask`/`next`, item 8 edges | NQ |
| Ask, answer, index, pointer, one-checker rows; golden less them | R1 |
| Index, `Selected` with rights rows, `show`, empty store as measured; U3 pre-check | NK |
| T1 (18) `checkKnowledge`; leftover dropped, named | NG, N4a |
| Saver's area and duplicates | NS |
| Launch object, probe launch point, grant, `Confirmed`, Codex unknown | NP |
| Arms grant and probe, no unmerged commit; N7 with selection | NE, N7 |
| Fork G (W-614LOQ): one checker on requirements | R1 |
| FACTORY.md 4, 5, 7, 8 | N0 |
| Agent-led road measured before N4c (W-616LOQ, L-473LOQ) | N7e |

B row "N4a; N4b; N4c; NQ later" -> "N4a; N4b; N4c; NQ (build node)".

## 6. Readers of each file part C touches

Scope: `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS` (as A 10); Grep, case-insensitive; each negative with a same-shape control.
- R-a `knowledge applicable|host_adapter probe|hosts/claude-code|data/hosts` over the repo less `forge/specs`, `forge/archive`, `logs` -> 27 hits, 12 files; live: `START.md`, `project_test.go`, `assignments.yaml` (free row text), `gate-rules.yaml` (`on_unknown`), `adapter.go`, `adapter_test.go`, `rows/package.go`, `forge/tests/test_score.py`, `measure/tools/arm.py`; records: `worklist.yaml`, two run texts under `measure/runs`.
- R-b `host-probe` over the repo less `forge/specs` -> 23 files; live `adapter.go`, `adapter_test.go`; rest `forge/archive`, `worklist.yaml`.
- R-c `knowledge\.(Context|ContextWithIDs)\(` over `factory` -> `context/context.go` only (control: `Context\(s` -> `cli.go`, tests).
- R-d `answer:` over `factory/tools` -> `knowledge.go` (2 refusals), `knowledge_test.go` (K1).
- R-e `follow_up` over the repo less `forge/specs`, `forge/archive` -> `forge/FACTORY.md` only (K8).
Answers:
- `questions/<n>.json`, `.answer.md` (new): `wait`, `status`, runner, `next`, said slot -- new in NQ; nothing outside `factory/tools/free`.
- `stages.jsonl` new rows: runner, `wait`, `status`, `next` -- NQ, N4a, N4b.
- `plan.json` `knowledge`: `checkKnowledge` (NG), runner (N4a), slots (NB), `wait`/`status` (N4b). `save.json` row `area`: T4 (NG), saver (NS).
- `assignments.yaml` rows `part_ask`, `part_ask_led`, `part_answer`, `part_knowledge`, `part_pointer`, `part_checkers` (R1), `part_grant` (NP): `rows/walk.go`, `assignments_test.go` -- unchanged (any identifier kind; stage null as `gate_return`); `free/brief.go` (NB, NQ), `ask.go` (NQ), `grant.go` (NP) -- new.
- `hosts/*.yaml`: `adapter.go`, `adapter_test.go`, `project_test.go` -- NP (then NE); `rows/package.go` (presence glob), `hook-points.yaml` -- unchanged; `START.md` -- NE.
- `host-probe.json` (gains `launch`): `adapter.go` (`selected`, `Checked`, `state`, `Proven`, `Status`) -- NP, `Proven` logic unchanged; `adapter_test.go` -- NP; `arm.py` (exit code only) -- unchanged; `test_score.py` fake -- NE.
- `launch-grant.json` (new): `grant.go`, `launch.go::Confirmed` (NP), runner (N4a); `arm.py` writes it only through `grant` (NE).
- `knowledge.go`, `cli.go` (NK): `context.go` (`Context` unchanged; goes in NE); `arm.py` knowledge cut -- old print unchanged until NE re-points it (B NE); `assignments.yaml` free row, `gate-rules.yaml` name `knowledge applicable` -- unchanged meaning; `knowledge-keys.yaml` -- read for `source_must_be`, unchanged, no E7 row (QC2).
- `forge/FACTORY.md` 4, 5, 7, 8 -- N0; `factory/RULES.md` -- untouched; `stages.py` -- the pre-check's branch only, never merged.
Blind spots (critic.md, Review form and plan gate): transitive -- `free run` spawned by `start` and `said`, one runner; built path -- binary rebuilt by CI; pinned values -- B N4b's "never `waiting`" row (re-scoped), golden briefs (less six rows), `pages_check_test.go` 7 rules unchanged; prose -- `START.md`, FACTORY.md; reader names in data -- none new.

## 7. What part C leaves to the story flow (siblings, nothing changed there)

The story's five stops for a person (FACTORY.md section 4) keep their closed-answer form and `run_stage.py`; its "critical question" row is the same rule as `ask`. When the story's stage launches move onto this launcher (A 2, BOOT provision 9) they take `ask`, `waiting`, `said --question`, the grant and `Confirmed` as they are; the story's knowledge read (common plus its area, FACTORY.md section 7) is unchanged here, and whether it moves to a planner's choice is the story plan's question; its `agent_led` joins `next` (its own plan).

## 8. Questions (each card runs on the recommendation)

- QC1. Another always-on class (brief 5 section 3 item 3)? Candidates: `any` keys that steer work (`commands`, `stand`, `test_timeout_s`). Rec: none beyond the person-sourced rows: the others are facts, not bounds, listed in the index and reachable by the pointer; the pre-check measures it. Cost: a stage needing `stand` reads it by `show`, one turn more.
- QC2. Person-sourced rows have no writer (K1), for the grant and A E7. (a) rec: `host_adapter grant` writes `launch-grant.json` from the person's offered token relayed by the entry agent (the trust of `said`), bound to the profile sha; the tool config path is part of it; no E7 key. (b) a person writer in the knowledge store for `source_must_be: person` keys: opens every person key (`access_scope`, `raise_permission`) to an agent's relay. Cost of (a): one tool config per machine.
- QC3. "Narrow access" of the grant screen (security acceptance). Rec: a later node; NP offers grant / none for the free rows' tools as one set.
- QC4. N7d needs no `resume_argv` on the shipped road. Rec: a package copy with `resume_argv` emptied, probed on that copy (the receipt binds its sha), named in the notes; no commit.
- QC5. Who grants on a measuring arm. Rec: `arm.py` records the grant as the operator's word (the Lead running the owner's measurement), named in the notes (W-616LOQ put the launch in this build; who grants on an arm is still unsaid).
- QC6. `web` beyond Playwright. Rec: server names from the granted config under `tool_config_servers`, each `mcp__<server>`; measured for `playwright` only.
- QC7. Brief 5 section 2 item 3 ("returns at once ... when an unanswered blocking question exists") against item 8 ("`wait --cap` over a `waiting` run prints `waiting`"). Rec: each question returned at once, once (`shown` row); later waits print `waiting` with open numbers; `status` re-shows the texts.

## 9. Small choices closed by the designer

Answers reach a stage after its own turns end (not between feed pages); all replies of a stage in one answer turn; a later reply goes to the last brief; files under `questions/`; `wait` shows the text, not `--blocks`; no `part_ask` on unattended runs (measured briefs); the planner gets the rights rows too; index cut 100 (`INDEX_LINE_CHARS`, like `MAX_PAGES`); `show <id>` as the one-row command; `knowledge` required only with a non-empty index; hello brief and cap in the profile; `launch-grant.json` its own file (`probe` stays the receipt's one writer); `ErrHostLaunch` typed in `launch.go`.

## Reading trail

Whole: brief 5 (both versions of section 3), A rev. 7, B, `factory/RULES.md`, `questions-to-person.md`, the security acceptance spec. In part: FACTORY.md 2, 4, 5, 7, 8; `knowledge/{cli,knowledge,keys}.go`; `knowledge-keys.yaml` (`key`, `source_must_be` of every row); `adapter.go` (profile, receipt, probe, state, Proven); `stages.py::Runner`, `route_doubt` line; `rows/walk_data.go`; `rows/schema.go`; `record/storage.go::Init`; `record-schema.yaml` header; `arm.py` install step; BOOT provisions 7, 9. Searches R-a to R-e, `"comparison"|"night"` over `factory` (tests, schema), `mask` in `stages.py` (3 lines). Bytes by Grep `\A(?s-u:.){N}` (hand-back).

similar: `said` carries checker and question replies (one command, two forms); `launch-grant.json` beside `host-probe.json` mirrors FACTORY.md 8 item 4 ("asked once, remembered"); `Selected` is the free twin of the story's "common plus own area" read; `checkKnowledge` mirrors T1 (10)/(13).

friction: K1 reaches A E7 and B ruling 6, already accepted; brief 5 section 3 rewritten mid-draft (W-615LOQ); brief 5 section 2 items 3 and 8 pull `wait` two ways (QC7).
