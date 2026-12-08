# t-9587: the code tools and hooks the light-factory design places in the customer package

Scout's final message, verbatim (copied by script from the worker's transcript), 08.12.2026.
Acceptor's note (not the scout's text): spot checks of 08.12.2026 -- (1) the negative claim "no factory tool first delivered in parts 5-10": the acceptor's own grep `(f|factory)/(tools|hooks)/[a-z_]+\.py` over parts 5-10 lists only names of the table below (see the accept line of t-9587); (2) the C3-5 quote "40 lines" read in part 3; (3) the transcript holds the Grep and Read calls the trail names. The size note: the dispatch's 2,000 words stood, the Lead's choice.

---

Verdict: complete for the 9 given spec files plus parts 5-10. Read-only run: no edits, no verification run, no journal accept/reject. The factory tools and hooks are listed by name and path only where the card gives them; forge and measure tools are named only.

Size note: the dispatch caps this at 2,000 words. CLAUDE.md Worker duties caps a final message at 2,000 characters. I followed the dispatch, because one row per factory tool cannot fit 2,000 characters. Lead to decide.

Spec keys (absolute paths, all under /home/user/Forge2-for-QAFactory/forge/specs/):
- P1 = .../20261125-forge2-light-factory-spec.md (section 4 card table)
- P2 = .../20261125-forge2-light-factory-spec-part2.md (C1-x forge cards)
- P2b = .../20261125-forge2-light-factory-spec-part2b.md (C2-1)
- P3 = .../20261125-forge2-light-factory-spec-part3.md (C3-x)
- P3b = .../20261125-forge2-light-factory-spec-part3b.md (C4-x)
- P4 = .../20261125-forge2-light-factory-spec-part4.md (A1, A6)
- P4-2 = .../20261125-forge2-light-factory-spec-part4-2.md (A9, A12, A18)
- P7 = .../20261126-forge2-light-factory-spec-part7.md (A27)
- P8 = .../20261126-forge2-light-factory-spec-part8.md (A28, A29, A30)
- P10 = .../20261126-forge2-light-factory-spec-part10.md (A35)
- MAP = .../20261126-forge2-amended-by-map.md (amender lists, used for the last column)
"f/" in the cards means factory/.

Factory tools, factory/tools/ (card, what it does, subcommands, who calls it, refusal and stage effect, (1) refuses or holds, (2) fixed form, amended by per MAP):

| Tool | Card | What it does; subcommands | Called by | Refusal, stage effect | (1) refuses/holds | (2) fixed form | Amended by |
|---|---|---|---|---|---|---|---|
| pages_check.py | C2-1 (P2b) | checks craft page <-> craft-pages.yaml row, sections, each id in one page; regenerates How checked | `--write-how-checked`; CI page job (P10 A34 reader list) | exit 1 on a defect; CI red; not a stage gate | yes, CI red only | sections `## Outcome`, `## Craft`, `## How checked`, `## Examples`, `## Seeded tasks` | A21 A26 A32 A33 A34 |
| record.py | C3-1 (P3) | the story record writer, batch all-or-nothing, lock; library `load()` | `init`, `add`, `revise`, `stale`, `empty`, `check`; performers (command lines), run_stage (start), critic (probes), ask (passes) | `refused: <n> rows; row <k> (<section>): ...; door: <fix> \| passes`; nothing written; a missing row becomes an X1 exit debt, stage `refused` | yes (refuses rows; `record busy` lock) | schema in factory/data/record-schema.yaml, read not coded | A2 A3 A4 A5 A7 A9 A15 A16 A17 A22 A24 A25 A26 A27 A28 A34 A35 |
| rows.py | C3-2 (P3) | loads every factory/data/*.yaml; `walk` = W1 (producer/reader check) | `load()` (every tool); `walk` at CI (W1 row); launcher at launch | W1 miss exit 1; launch refused naming file and card | yes (launch refusal; CI red) | stages.yaml columns: reads, leaves, craft, exit, critic, stop, outcome | A3 A4 A6 A7 A8 A10 A12 A16 A21 A24 A26 A27 A28 A31 A32 A33 A36 B16 |
| context.py | C3-2 (P3) | writes runs/context-<stage>-<group>-<n>.md; prints start_load_bytes; relaunch block | `--story --stage [--group] [--relaunch <file>]`; run_stage at each launch | over window: exit 3 `over window: <n> > <w>`; run_stage moves to `no_move`; no cut file | yes (launch refused on exit 3) | context file path; the tool command-line list | same as rows.py |
| exit_check.py | C3-3 (P3) | evaluates gate rules at exit or after_critic; closed predicate list | `--story --stage [--group] --when exit\|after_critic`; run_stage at each return | exit 1 debts -> stage `refused`; exit 2 unreadable (door `record.py check`); exit 3 unknown -> launcher stops, named | yes (debts; never `met` on an unread row) | YAML: story, stage, group, when, verdict, debts, unknowns, provisional | A3 A4 A6 A7 A8 A9 A16 A23 A24 A25 A26 A27 A28 A30 A33 A34 A36 |
| world.py | C3-4 (P3) | per-group file diff (X3): `snapshot` at launch, `diff` at exit | `snapshot`, `diff`; run_stage (snapshot, only when a world_unreferenced row exists) | no refusal; no snapshot -> `unknown: no snapshot`, never `compared`; no VCS -> `unknown: no VCS` | no (unreferenced files become an X3 debt in exit_check) | runs/world-<stage>-<group>.yaml; {status, why, unreferenced, runs_unreferenced} | A8 A16 |
| docs_build.py | C3-5 (P3) | builds person documents and the bug_or_not form by code; `--preview` before critic | `--story --doc <id> \| --form bug_or_not`, `--preview`; run_stage (preview, build); critic | no refusal; author text over 6144 bytes built whole -> D1 debt -> `after_critic` refused (door `revise`) | yes (holds through D1) | fixed document sections and row budgets (understanding: "40 lines; requirement rows 15 then and N more"); factory/templates/<id>.md | A2 A3 A4 A5 A6 A7 A22 A24 A25 A26 A27 A28 A29 A30 A33 A34 A35 A36 |
| knowledge.py | C3-6 (P3) | sole writer of the project knowledge file (keys, defaults, sources) | `get <key>`, `set <key> --value --source <words>\|found:<how> --by`, `list`; readers listed in the card (context, run_tests, evidence, exit_check, docs_build, dashboard, world, hooks) | `set` without `--source` refused; unknown key refused ("add a key row (factory finding)"); unreadable file -> error, never defaults | yes, refuses writes; no stage effect stated | key table, e.g. `work_root` default `.light-factory`, `marathon_minutes` 20 | A1 A2 A6 A7 A8 A9 A10 A26 A27 A29 A30 |
| run_stage.py | C4-1 (P3b; A29 in P8) | the launcher and state machine; one move per call; spawns each performer as a child | `start --story --route --mode [--stage]`, `next --story`, `resume --story`; A29 adds `release --story --stage [--group] --reason` | `no_move` on host launch error, timeout or third identical refusal; `stopped` on unsettled follow-ups; `cut` ladder; stand busy -> `waiting` | yes (holds stages and launches) | 13 state names; env FACTORY_STORY/STAGE/GROUP/AGENT and FACTORY_KIND; runs/conductor-<n>-in.yaml | A1 A2 A3 A4 A5 A12 A13 A14 A19 A24 A27 A28 A29 A30 A34 A36 |
| critic.py | C4-2 (P3b) | critic launch for G3/G4/G6; writes critic_findings, probes, reason_verdicts; byte-copy probes restored with sha256 | `--story --stage [--group] --gate G3\|G4\|G6 --round <n>`; run_stage at in_critic and fix_round | restore mismatch -> restore again, then `no_move` with both hashes; critic launch fails -> `no_move`; findings -> `fix_round` | yes (holds through no_move, fix_round) | runs/probes/<probe-id>/ | A1 A7 A13 A16 A22 A25 A34 |
| ask.py | C4-3 (P3b; A28 in P8) | writes question rows and messages; stores answers byte-equal; sole writer of `passes` and reason_verdicts | `ask --story --form <f> [--doc] --batch <file>` (+ A28 `--cause --tried --follows --unsettled`, A4 `--lang --rows`); `answer --question --words --speaker [--option]` | `refused: cause <id> owes what was tried: <ways>; door: try them, or --tried "<way>: not possible -- <why>"`; unknown doc id refused (D3); empty answer = no answer; third follow-up refused, target -> `stopped: unsettled` | yes (refuses; holds at_stop and held) | questions.yaml fields: id, form, text, tried, options, doc_ids, holds, addressee; runs/questions/<id>.md in comparison | A3 A4 A5 A6 A25 A27 A28 |
| run_tests.py | C4-4 (P3b; A9 in P4-2; A29 in P8) | runs a test command, keeps raw output whole, summary by runner form; runs and results rows; prints at most 20 lines; A9: build identity at each run start | `run --story --stage --group --command\|--key test ...`; `record --output --command --obtained-by` | no refusal: unmatched output -> `summary: unknown`; empty -> `unknown: empty output`; non-zero with no parse -> `red: unknown cause`, never green; timeout -> `status: timeout` | no (results feed G4 exits) | factory/data/runner-forms.yaml; runs/<run-id>/output.txt | A1 A2 A9 A14 A25 A27 A29 A35 |
| evidence.py | C4-4 (P3b) | captures screenshot/text/file via key `commands.screenshot`; stores evidence with sha256; attach for agent files | `capture --story --check --obligation --phase --kind`; `attach --file --why`; performers at product, tests, reds | no capture command -> no evidence row ("no capture command: executed by agent, no evidence"); attach -> obtained_by agent, not G4.2 evidence | no | <story>/evidence/<id>; obtained_by values | same as run_tests.py |
| host_adapter.py | C4-5 (P3b) | translates host events to a neutral form, renders verdicts, builds the launch line, registers and probes hooks | functions `event(raw)`, `render(verdict)`, `launch_line(profile, role, prompt, model)`; CLI `register --print`, `probe --point <p>` | broken profile refused at load, naming the field; closed point UNPROVEN -> run does not start (P7 A27) | yes (refuses at load; holds run start) | profile factory/data/hosts/claude-code.yaml; neutral event {point, tool_kind, paths, command, agent, group, story} | A1 A2 A12 A13 A18 A27 A35 B17 |
| journal.py | C4-6 (P3b; A29 claim kinds in P8) | the sole writer of runs/journal.jsonl, under lock | `write --story --event <kind> --json <fields>`; run_stage, observe hook, run_tests, stand | a label event naming no refusal is refused by journal.py | yes (refuses that event) | kinds: launch, observe, refusal, docs_given, label, stop_wait; plus A1 and A29 kinds | A1 A17 A27 A29 A30 A35 B4 B16 |
| dashboard.py | C4-6 (P3b; A35 view in P10) | figures per agent and story from journal and record; money only on stdout from --rates | `--story <id>\|--all [--rates <file>]`, `--out <file>`; the person and the Lead | no refusal; no journal -> "no journal for story X"; no rates -> money unmeasured | no | factory/data/dashboard.yaml view rows: id, group_by, figures | A1 A17 A27 A29 A30 A35 B4 B16 |
| export_md.py | C4-8 (P3b) | writes delivery/md/cases.md and bugs.md; adds a delivery row | `--story <id>`; delivery target md (C3-7 `tool: export_md.py`) | no refusal; no checks -> "no cases recorded" | no | templates export-cases.md, export-bugs.md | A25 |
| stand.py | A9 (P4-2; owned under C4-4); extended by A29 (P8) | sole writer of <work_root>/stand-lease.json (holders; state known/unknown/resetting); probe block | `probe --story`; `lease`, `release --name --reason`, `status`, `mark unknown --run <id>`, `reset`; run_stage S1-S7; run_tests torn marks; the person | stand busy -> nothing launched, stage `waiting`; stand lock busy -> refused, nothing claimed; reset fails -> `critical` question stand_unknown | yes (holds stages) | state words known \| unknown \| resetting | A29 A30 (A30 edge only) |

Factory hooks, factory/hooks/ (card; what it does; caller; refusal; (1); (2); amended):
- outward_write.py: C4-5 (P2 names only the point); refuses writes outside the launch scope, `repositories` and `work_root`; host before-tool on write/edit/exec; refusal door "permission row from the person"; unknown root -> that write refused, other work goes on. (1) yes. (2) verdict {decision: allow|refuse|note, reason, door}. Amended: A1 A2 A12 A13 A18 A27 A35 B17.
- secrets.py: C4-5; refuses a write/edit/exec whose text matches the table; absent table or crash on a closed point -> refuse. (1) yes. (2) factory/data/secret-patterns.yaml (id, kind, pattern, what), the one secret table (C1-5). Amended: same as outward_write.py.
- observe.py: C4-5; after-tool on all tools; writes an `observe` journal event through journal.py. Point `observe` is open, floor X3. (1) no. (2) none. Amended: same as outward_write.py.
- after_compaction.py: A18 (P4-2), amends C4-5; prints story, stage, group, latest context path, record path; `need: append`, never blocks; prints "record unreadable: run record.py check" when the record is unreadable. (1) no. (2) that printed line. Amended: none in MAP.

By grep: none. The grep over parts 5-10 found no factory tool or hook first delivered there. Every mention names a tool already carded in the given parts. The same pattern does return hits in parts 6-10, so the search works. stand.py is first delivered in P4-2, which is given.

Named only (forge or measure side, by path and card):
- forge/tools/ci.py (C1-6), forge/tools/snapshot.py (C1-4).
- forge/tools/journal.py (C1-4): same name as factory/tools/journal.py. Two different tools.
- measure/tools/arm.py, measure/tools/score.py (C0-4); measure/tools/seeded.py (C2-6); measure/tools/price.py (B4, in part4b, not given).

Not tools: factory/tools/x.py is a test fixture (P2, C1-2). secret_rows.py, collect.py and k.py appear only in drafts and reviews, not in the spec parts. 14 distinct factory/tests/test_*.py are named by cards and skipped.

Trail:
- Grep, content, factory/(tools|hooks)/[a-z_]+\.py over the spec folder; (f/|factory/)(tools|hooks)/ over parts 5-10; ^#{2,4} over given parts and 5-10; Delivers over the given set and 5-10 (partial output); tools/|hooks/ over P1; price\.py, stand\.py, ci\.py, snapshot\.py, arm\.py, score\.py, seeded\.py over spec files; `(?i)(new|NEW).{0,80}\.py` over 5-10; `factory/hooks/|f/hooks/|new tool` over 6-10; bare `[A-Za-z_]+\.py` over P4, P4-2, P4-3, P5 (partial, omitted lines).
- Read whole: MAP; P3b; P3 (cards section); P2b (C2-1); P7 (A27); P8 (A28-A30 cards). Read in ranges: P1 (card table, section 3 region); P4 (A1); P4-2 (A9, A12, A18); P4b (B4 only); P10 (A35 only); P9 (B17 head only); P6 (A26 tail).
- Not read: P4-3, P5 (except grep), P6 (except tail), P9 (except B17 head), P10 (except A35; the rest by grep), P4b-2/-3/-4, P2 (C1-x), recon, reviews, plan, drafts (names by grep only).

Not done:
- Parts 5-10 were checked by grep for tool names, not read in full. A missed tool would show as a name outside the set above. The grep found none.
- Amendment lists come from MAP as written on 26.11. Any later card not in MAP is not listed.
- Forge and measure tools got no Delivers detail (forge tools are out of scope).
- The "Called by" column rests on the card text. No code was checked, and no run was done.
