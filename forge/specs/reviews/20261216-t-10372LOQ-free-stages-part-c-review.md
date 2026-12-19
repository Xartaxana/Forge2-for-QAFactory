#  Review t-10372LOQ: free stages part C (plan gate, commit a9603e7)

verdict: blocker -- failure_class: capability (4 blocking, 7 fix before merge, 3 minor)
brief 5 carried (Q1): fit_with_fixes -- sections 2, 3, 3a, 4 carried; section 2 item 6 bent on the agent-led road (F5); section 6 second arm lost (F6)
buildable (Q2): fit_with_fixes -- F7-F10, F13, F14 leave guesses
contradictions and order (Q3): blocker -- mode producer after its readers, B Q10 contradicted unnamed (F4); no cycle; one writer per file holds
NP safety (Q4): blocker -- a launched stage can widen its own rights (F1); row tools and config not bound to the grant (F2)
NQ states (Q5): blocker -- an answer can be lost or delivered twice (F3)
NK (Q6): fit_with_fixes -- empty store byte-identical, rights rows reach every stage, unknown id never stops; F13
facts (Q7): fit_with_fixes -- K1-K10 checked; K10 and K8 control miscounted (F15)
one road: fit -- knowledge reaches every stage through one `Selected` with one pointer; launch through one profile row; Codex by its row
factory node: fit -- NQ, NK, NP carry `project differs:` and `free agent:`
variety: fit_with_fixes -- an unknown `--mode` word becomes `unattended` silently (F4)
class completeness: launch rights walked on every writer of `launch-grant.json`, `host-probe.json` and `questions/*` (agent, stage, person relay); NQ states walked on both roads and on the unattended/live axis; sibling story flow walked (F12)
probe: none -- plan gate, no code

## Findings (ranked)

F1 (blocks; NP `grant.go`, N4a delta; brief 5 section 4 item 2). A launched stage has `exec` (`Bash`): it can run `factory host_adapter grant --answer grant --tool-config <its file>` (an offered token, recorded `source: person`) or write `launch-grant.json`/`host-probe.json` itself. The grant is re-read per launch (N4a: withdrawal mid-request; `Command(..., grant.ToolConfig, row.tools)`), so the next stage starts with MCP servers the person never named. It can also answer its own blocking question by `factory free said`. QC2's accepted limit is the entry agent's relay, not a launched stage; NP's "foreign instructions -- pass" does not hold.

F2 (blocks; NP `Confirmed`, `grant.go`, N4a delta). The grant records `tools` and a config path. Nothing compares them at launch: `Command` gets `row.tools`, and `web` expands over the servers read from the config file as it is at launch. Input: grant on tools [read, write, exec, web] with config {playwright}. A package update adds a tool word to a free row: the digest changes, the probe re-runs, the grant still matches the profile sha, and the new tool launches. Or someone adds server `x` to the config: `mcp__x` is allowed. Both widen rights without the person.

F3 (blocks; NQ `said`, `run.go`). Lost answer: the runner checks the replies (q1 unreplied) at stage end, `said` appends the reply and reads the state as `running`, so it spawns nothing. The runner then writes `waiting` and exits 0. The request now sits in `waiting` with every reply in, and `said --question 1` is no longer an open question. Only `without` or `stop` remain, so the person's word never reaches the stage. Twice: two `said` calls (two questions, or "### reply 2") each see `waiting` with all replied and each spawn `free run`. Two runners each deliver the answer turn. NQ puts only `ask` under the store lock and names no single-runner guard.

F4 (blocks; NQ `start --mode`, N4a and NB deltas, NE; brief 5 section 2 item 6; B Q10). The mode is produced in NQ (step 8) but read earlier: N4a (step 4) tests "stopped `host_launch` (comparison)", NB (step 3) "comparison -> no `part_ask`". No card makes a measuring arm unattended (`arm.py` keeps `MODE = "comparison"` in its own rows; the entry agent runs plain `free start`), so N7 runs live with `part_ask` and a blocking question leaves it `waiting` with nobody to answer, voiding item 6. "another -> `unattended`" makes a typo a silent default. B Q10 ("`start` runs live only") is contradicted unnamed.

F5 (fix before merge; NQ `next`; brief 5 section 2 items 6, 7). `next` with an open question "prints `waiting` ... no gate" and has no unattended branch. An unattended agent-led run (N8's plan-only road, `resume --choice without` on an unconfirmed host) stops, which breaks "never a stop when unattended" (NQ edges).

F6 (fix before merge; N7e; brief 5 section 6). The second arm is lost: "if the goal is missed, a second arm: the leading agent hands each stage's brief to a subagent of the host". "no hook" is also dropped.

F7 (fix before merge; N4a delta, N4c; security acceptance "road change"). A grant withdrawn mid-request leaves "the rest agent-led", but N4c's build is "unchanged" and no card says how `next` picks up a request the runner started (which stage is next, `knowledge_dropped`, carried questions). On the agent-led road, `checkKnowledge` sits outside `Gates`, so `next` would either miss it or treat a leftover as a `plan_form` dead end.

F8 (fix before merge; NP tests, `Command`). Row order [read, write, exec, web] gives `--allowedTools Edit Write Bash mcp__playwright`; the measured `harness` has `Bash Edit Write mcp__playwright`, so "argv equals the measured harness" fails. Undecided: `tools_flag` on an empty list (hello launch); `web` expanded by the word in code; base `argv` holds `--permission-mode acceptEdits`, so every launch, the hello one too, may edit files and `read` "says read files" overstates; the hello launch's folder is not named.

F9 (fix before merge; NQ `said`, answer turn). Three things are left to the builder. "Open" is not defined: "refuses an n not open" conflicts with "a reply after its answer turn: kept". Which replies fill `part_answer` `%(reply)s` (first, last, all) is not said, and "first reply" in "brief, first reply, `part_answer`" means the stage's own reply, not hers. `said` in `dead_end` is not covered.

F10 (fix before merge; NP `part_grant`, N4a delta). NP prints `part_grant` "while ... no record exists for this sha", which means every start. N4a prints it "once per profile sha", which needs a memory of the print. These contradict each other.

F11 (fix before merge; NP; Changing the factory). Code says `adapter.go::state` "Local receipts ... can never grant authority" and `record/storage.go` "Never use a record row or a successful integrity check to confer a right or a launch". NP makes a receipt check one condition of a launch, but names neither comment nor says the authority is the grant's alone.

F12 (minor, seam; section 7 sibling). The story cannot take these "as they are": `ask`/`said --question` resolve a free `--task` and its `stage_start` row; the grant holds the free rows' tool words only; `write_work` (K7) has no `tool_argv` entry, so a story stage with it never launches on a granted host.

F13 (minor; NK `Index`, NG). `Index` prints each row's first line but is not said to go through `s.RedactText`, as `ContextWithIDs` and `show` do. When `knowledge` is absent or not a list and that problem is still left after the one return, the runner's move is not said (no id to drop).

F14 (minor; NB delta vs NQ `brief.go`; section 4). Both cards build "append `part_ask` unless unattended". The shared-file list leaves out `free/testdata/stub/` (N4a -> NQ).

F15 (minor; K10, K8). `knowledge-keys.yaml` has 27 rows, 16 `person` and 11 `any`, not 12. `grep -c follow_up_max forge/FACTORY.md` gives 2, not 1.

## Fixes (a designer applies these without asking)

1. NP + N4a: `grant` and `said --question` refuse inside a launched stage. The runner sets `FACTORY_FREE_STAGE=<task>/<stage>` in the launch environment (not in `env_drop`). Add `deny_argv` rows `Bash(factory host_adapter grant:*)` and `Bash(factory free said:*)` (profile data). `wait`/`status` print a grant written after `start`. Name the known limit: an agent with Bash can unset the variable. Tests: a stub stage calls `grant` -> refused, grant unchanged; it calls `said` -> refused.
2. NP + N4a: snapshot the grant at `start` (tools, config path, config sha256, server names). Per launch the grant may only narrow (`none` stops launches) and never widen. `Command` gets `row.tools` ∩ `grant.tools`, and a row tool outside the grant -> the launch is refused, the road goes agent-led, named. A config sha other than the grant's -> no `web`, named. Tests: a row tool not granted -> not in argv; a server added to the config -> no `mcp__x`.
3. NQ: `said` (append + state read + spawn) and the runner's final reply check + `waiting` write run under one store lock (`s.Locked("free-<task>")`). `free run` refuses to start while a live runner pid holds `running` (N4b row). Tests: a reply landing between the check and `waiting` -> answer turn runs; two `said` at once -> one runner, one answer turn.
4. Move the mode into N4a: `start --mode live|comparison|night` read through the existing split of the `record-schema.yaml` header (`record/storage.go` form, one reader), an unknown word refused naming the words, recorded in `stages.jsonl`. NQ only reads it. NE: `arm.py` gives the harness a mode carrier `start` reads (designer names one, with a test in `test_score.py`). Name B Q10 as overridden in section 1/2.
5. NQ `next`: unattended -> `carried` rows, gate, next brief. Test: an agent-led comparison run with an open question reaches `free_final`.
6. N7e: add the second arm (each stage's brief to a host subagent) when (1) or (2) misses, and "no hook".
7. N4c delta: `next` resumes a runner-started request from `stages.jsonl` (last gate row, its next stage); `checkKnowledge` joins T1 in the shared step function on both roads. Test: grant withdrawn after T2 -> `next` prints `free_check`'s brief.
8. NP: tools in row order and the test compares the `--allowedTools` group as a set; an empty list prints no `tools_flag`; expand when a `tool_argv` entry carries `%(server)s`, never by the word `web`; the hello launch runs in a new empty folder under `probe/`; `read`'s `says` names that edits are auto-accepted (QC3 grants one set).
9. NQ: open = no reply yet. A reply to an answered question is appended and carried to the said slot. `%(reply)s` = every reply so far, in order, verbatim. Say "the stage's own reply". `said` in `dead_end`: kept, used by `retry`.
10. One rule: `part_grant` printed by every `start` while no record exists for this sha (drop "once").
11. NP edges: rewrite the two comments to say the receipt confirms the launch works and the authority is the grant's; name AR-5 and the storage.go line.
12. Section 7: replace "as they are" with the three gaps of F12, a node for the story's move.
13. NK: `Index` goes through `s.RedactText`. N4a: a leftover non-list `knowledge` -> treated as [], `knowledge_dropped` "field", run goes on.
14. Keep the `part_ask` append in NQ only (NB renders without it). Add `free/testdata/stub/` N4a -> NQ to section 4.
15. K10: 11 `any`. K8: control 2.

## Spot-checks (all ten K facts, by Read/Grep of the carrier)

K1 `sessionObservation`, `runSet` personOnly (Grep `answer:` over `factory/tools`: 2 hits, positive); K2 `ContextWithIDs` skips ids for key values; K3 `cli.go` table: no `show`; K4 `probe`/`state` "unknown: not probed"; K5 header `mode`, `storage.go` split; K6 `arm.py` probe, `test_score.py` fake; K7 `walk_data.go` tool words; K8 0 in `factory` (control `ticket_prefix` 2 files); K9 `stages.py` masking line and regexp; K10 27/16/11. Argv order: `stages.py::Runner.run` against brief 5 Facts `harness`.

## RULES.md headings

Minimal code: applies, met. Refusals and doors: applies, met but for F4. Text shown to a person: applies, met. Contracts between code and roles: applies, met. Identity and evidence: applies, broken at F3. Delivery and reporting: applies, met. Measurement and money: applies, met. Writing factory code: applies, broken at F8. Universality: applies, broken at F4. One action, one way: applies, met. Continuity: applies, broken at F4. Changing the factory: applies, broken at F11.

## Trail

Read: part C, brief 5, B (1-300), `factory/RULES.md`, `adapter.go` 75-430, `knowledge.go` 113-465, security acceptance 5-84; Grep/parts of `cli.go`, `stages.py`, `record-schema.yaml`, `storage.go`, `walk_data.go`, `arm.py`, `test_score.py`, part A mode words; a Python count of `knowledge-keys.yaml`; `grep -rli state.exits factory` (RULES only). No edit outside this file.
