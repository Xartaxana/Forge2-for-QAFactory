# Spec walk phase 2b: C4-4, C4-8 and seams О2, О4 (designer t-9609, draft r0, 08.12.2026)

Brief: `forge/specs/20261208-spec-walk-p2-4-brief.md` (row p2b, its amend lines, seams T4, T5). Base: spec files and `factory/RULES.md` in `/home/user/wt/merge-20261208` (commit cd2b6e0 by the dispatch; no shell here). Each Old quote: one matching line there by Grep (section 9); a whole line is quoted `head` ... `tail`, each found once.

## 1. Frame: variety walk, invariants, checks and their owners

Variety walk (frame section 1 axes):
- axis 1 (language, commands, repos): touched lightly -- the test command stays key `commands`; no runner name in tool code (K5); a project report file of any format enters by `--report`.
- axis 3 (test command, runner forms, test roots): touched -- runner forms are help, never a condition; unknown output -> raw kept, run counted, the critic judges at G4 (applied p1c axis-3 line); report files kept whole, never parsed.
- axis 6 (result destinations): touched -- one `delivery` row per item and destination with its own state and receipt (О2); `md` stays the default and the preview.
- axis 7 (stand, rights): touched -- X5's permission is per item; a retry after an unknown outcome only after a re-check; no right taken from found text.
- axis 13 (first story without onboarding): holds -- defaults `test_timeout_s` 1800, `evidence_place`, `md`; no key needed to run, record, capture or bind.
- axes 2, 4, 5, 8, 9, 10, 11, 12: variety: none -- the capture command is the project's own for any surface (2); `executable_where` keeps its meaning and gains a door (4); no source, stop, form, language or risk choice is read here (5, 9, 10, 12); `record` and `bind` read no host field (8); parallel attempts keep separate artifacts by artifact id, `group` stays `record.py`'s (11).

Invariants touched and how each holds (frame section 1; `factory/RULES.md` Universality across projects):
- AR-7, P26: another road counts with `obtained_by`; manual proof tool-recorded; `attach` uncounted. Check: K3, K4, test row "record road".
- AR-9: each new exit names a door (`unbound` -> `record.py bind`; `evidence lost` names the loss); no new refusal of content. Check: K7.
- AR-14: the re-bind is `record.py bind`, the one writer; no second road for a late row. Check: C3-1 K12.
- AR-27, AR-28: an unbound artifact, an unknown delivery, an unre-run agent-road run never read as passed or delivered. Check: section 6.
- AR-29, P27: code never parses a foreign report form nor judges a re-run's agreement beyond both summaries; the critic judges. Check: K6, K8.
- Л: output and report files kept byte for byte; the 1 MB tail binds only the parse. Ж: comparison and night take the same roads, no outward item.
- RULES "Open variety is a role's judgment": unread output -> `summary: unknown`, named, the role judges; one fixture unlike the default (a runner in no row). Check: test line. "Closed variety lives in data": runner forms are rows; evidence kinds take `other:<words>`. Check: K5, kind row. "Every form ... is a default": case and bug forms, places, destination (C3-5, C3-6, C3-7). Two questions: each card answers `project differs:`, `free agent:`.

Checks this draft adds or alters, with owner and class:
- `runs.command_from`, `rerun_of`, `artifact`, `reports` written by `run_tests.py`: data (code), shape.
- a re-run counts only with a `critic.py` launch event behind its `by`: data (code), xref -- the N6 writer gate pattern of C3-1.
- each agent-road run has a counted re-run: data (code), presence -- carried by gate row G4.5, fork F2 (another writer's text).
- the re-run agrees with the recorded run: judgment (critic; P27), acted on by the fix round or the report; code prints `same|differs|unknown` only.
- `bind` re-hash and input applicability: data (code), xref.
- an unbound artifact holds the stage: data (code), xref -- existing X3 over C3-4 `runs_unreferenced`, unchanged.
- `delivery.state` enum: data (code), shape; receipt, attempt, why present per state: judgment (critic at G6.C reads them with the facts), no new gate.
- re-check of the destination before a retry: judgment (performer; critic at G6.C), no code gate (X5 unchanged, section 8).
- X5 permission per outward item: safety (P13), unchanged meaning.

Direction of error and adversarial inputs: the `error direction` line of C4-4 (P6). Beyond it: an `unknown` publication posted again blind shows per item (a revise without `recheck`) to the critic at G6.C. Errs green on: a fabricated result of a test the critic did not pick inside a multi-test recorded run (F1 (b) closes it at a cost); a duplicate publication made before any row is written (the factory cannot stop a write it does not perform; X5's hook stays the pre-write net).

## 2. Passages (Old -> New)

**P1 -- part 3b, C4-4 Delivers.** Old: "- Delivers: `run_tests.py run --story" ... "(C3-5 "Left to you")." New (two lines):

- Delivers: `run_tests.py run --story --stage --group --command "<cmd>"|--key test [--tests <paths>] [--obligations <ids>] [--timeout <s>] [--report <path>]... [--rerun-of <run-id>]`: raw output kept whole (`<story>/runs/<run-id>/output.txt`, exit code, command, `command_from: key:test|agent`, cwd, start, end); each `--report` file the project's tool writes (a junit XML, an HTML report, any form) copied byte for byte into the same folder with its sha256, never parsed by code (P27); summary a helper (plan spec-walk ruling Е), never a condition of writing or counting the run: the first matching `runner-forms.yaml` row (`id`, `detect`, `summary` (passed/failed/skipped/error groups), `per_test`), else `summary: unknown` (axis 3); `runs` row (`artifact: <run-id>`, `reports`, `rerun_of` when given) + `results` per linked obligation (`green|red|not_reached|setup_stopped`, plan V19), `obtained_by: run_tests.py`; timeout from key `test_timeout_s` read through `knowledge.load` (C3-6; a default the project's practice or the person's word replaces, ruling К), `--timeout` over it; prints at most 20 lines: counts, failing tests then "and N more", raw path, and the line "read <raw path> by searching for a test name, not whole" (advice, never a refusal; L-114). `run_tests.py record --output <file> --command "<cmd>" --obtained-by "<how>" [--obligations <ids>] [--report <path>]...`: a run by another road (frame 1, AR-7), the output copied byte for byte to `<story>/runs/<run-id>/output.txt`, counted with `obtained_by`; its help and its print say: send the project tool's output to a file first (`<cmd> > out.txt 2>&1`) and record that file, so the output never passes through the agent's context (advice, never a refusal; L-114). A check whose `executable_where` is another place -> not run here, `not executable here: <where>` (C3-5 "Left to you"); door: a run made at that place enters by `record`.
- Agent's road and the critic's re-run (seam T5; L-114): a live run whose `obtained_by` is not `run_tests.py`, or whose `command_from` is `agent`, rests on the agent's word (it supplied the output or the command). At G4 the critic re-runs at least one test of each such run itself, on the intact tree, by `run_tests.py run --rerun-of <run-id> --tests <its pick>` from its critic launch (C4-2), before its probes; the re-run counts only when its row's `by` matches a `critic.py` launch event in the journal (as probes, C3-1 error direction). `--rerun-of` prints per test it reads in both summaries `same|differs`, else `unknown`; the critic judges. Same outcome -> the recorded run stands; another outcome or the test not found -> a `critic_findings` row naming both runs (a fix round, C4-2; with rounds spent, to the report with both outcomes); no counted re-run after the critic's last G4 round -> the run's results are "not proven: recorded, not re-run by the critic", never under Proven (gate row G4.5). A probe does not replace the re-run: it shows the test can fail, not that the recorded green happened.

**P2 -- part 3b, C4-4 evidence.** Old: "- `evidence.py capture --story" ... "with the why (N8), not by `other`." New (two lines):

- `evidence.py capture --story --check <id> --obligation <id> --phase before|after --kind screenshot|text|file|other:<words>` runs the project's own capture command (key `commands.screenshot`, C3-6: whatever tool the project captures with -- a screenshot, a trace, a video, a log) or reads the named file itself, stores it under key `evidence_place` read through `knowledge.load` (C3-6, default `<story>/evidence/`; S2) as `<id>` with sha256 and time, writes the `evidence` row (`artifact: <id>`, `obtained_by: evidence.py`, P26); a kind word outside the closed words is kept as said, never refused (ruling Д). `evidence.py attach --file --why` (agent-supplied) -> row `obtained_by: agent`, not counted by G4.2 as evidence (fix 13); the obligation closes by the named reason `executed by agent, no evidence` with the why (N8), not by `other`.
- Artifact saved, row refused (seam О4): both tools keep the bytes first, then write the row. When `record.py add` refuses or cannot take the row (record busy past `record_lock_wait_s`, record unreadable, any refusal), the artifact stays where it is and the tool writes `<story>/runs/<artifact-id>/bind.yaml`: the batch it tried, the artifact path and sha256, and its inputs (story, stage, group, check and obligation ids, command, build identity when A9 recorded one, capture time, the refusal text); it exits 3 printing `unbound: <artifact-id>; refused: <reason>; door: record.py bind <artifact-id>` (C3-1). An unbound artifact is an unreferenced run under `<story>/runs/` for X3 (C3-4 `runs_unreferenced`), so a stage never exits over it and a refused write never reads as a closed stage. The story folder not writable -> nothing kept, exit 4 `evidence lost: <what>; <why>`, no row; the obligation's G4.2 debt stays.

**P3 -- part 3b, C4-4 deps.** Old: "- deps: C3-1, C3-6; F10." New: "- deps: C3-1 (`record.py add`, `bind`, `load`), C3-4 (X3 sees an unbound artifact), C3-6 (`commands`, `test_timeout_s`, `evidence_place`), C4-2 (the critic's re-run); F10."

**P4 -- part 3b, C4-4 keys.** Old: "- keys: K1 unmatched output" ... "(C1-2 counter)." New: "- keys: K1 unmatched output -> `unknown`, raw kept byte-equal, the run counted; K2 timeout -> `status: timeout`, raw kept; K3 a `record` run counts with `obtained_by` and is on the critic's re-run list, as is a `run` with `command_from: agent`; K4 capture without a capture command -> no evidence row, line "no capture command: executed by agent, no evidence"; K5 no runner name in the tool code (C1-2 counter); K6 a `--report` file kept byte-equal with its sha256 and named in the row, never parsed; K7 `record.py` refusing the row -> artifact kept, `bind.yaml` written, exit 3 with the door, and a later `record.py bind` lands the row once; K8 `--rerun-of` writes `rerun_of` and prints `same|differs|unknown` per test; K9 key `test_timeout_s` read through `knowledge.load`, `--timeout` over it."

**P5 -- part 3b, C4-4 edges.** Old: "- edges: output 0 bytes" ... "timeout default `test_timeout_s` (data, 1800)." New: "- edges: output 0 bytes -> summary `unknown: empty output`, never `passed`; output over 100 MB -> kept whole on disk, summary from the last 1 MB, line says so (the bound limits the helper's parse, never the content; ruling Л); non-UTF-8 -> raw bytes kept, summary decoded with replacement and marked; exit 0 with failed tests in the summary -> results follow the summary, discrepancy named, the critic judges the run against its raw output at G4 (ruling Е); exit non-zero with no parse -> run `red: unknown cause`, never green (AR-28); timeout default key `test_timeout_s` (1800); a `--report` path absent after the run -> `report missing: <path>` named, the run kept; a second `bind.yaml` for one artifact -> the later kept, both named; a row naming an `artifact` a live row already names -> no-op, named (C3-1; a retry after a lost answer never doubles a run); the record refusing again at `bind` -> nothing changes, exit 3 again with the door; comparison and night -> the same roads, the re-run and `bind` included (ruling Ж)."

**P6 -- part 3b, C4-4 test, with four lines before it.** Old: "- test: `factory/tests/test_run_tests.py`" ... "battery on runner output | rule 11." New (five lines):

- project differs: test command -> key `commands` (found or said); runner output form -> a `runner-forms.yaml` row helps, none -> `summary: unknown`, raw kept, the run counted, the critic judges (axis 3); the project's own report files (junit, HTML, any) -> `--report`, kept, never parsed; its own runner, CI or script -> `record` with `obtained_by`; timeout -> `test_timeout_s` (practice or word); capture tool and evidence kind -> key `commands.screenshot`, `--kind other:<words>`; evidence place -> `evidence_place` (a folder found inside the granted roots, no question; outside, the person's word); `runs/<run-id>/`, `bind.yaml`, result states, `--phase` words -> n/a -- package-internal (ruling И).
- free agent: no -- a free agent runs tests its own way and reads their output; the factory takes that run as it is (`record`), keeps output and reports whole, parses only as help, and adds what a free agent's reviewer would ask for: a manual pass proven by a tool (P26), one test of an agent-supplied run re-run by the critic, and an artifact never lost when the record is busy.
- third question: `run_tests.py` -- a small helper of the record form: it binds a run (command, output, reports, build, obligations) to the record; neither gate nor safety; the parse is optional help (rulings З, Е); stays. `evidence.py` -- kept by the owner for the manual pass (W-353): the tool side of P26, stays without relaxation; it hinders the agent in nothing (any project capture tool, any kind word, `attach` always open). `runner-forms.yaml` -- data of that helper, never a condition.
- error direction (a `record` run counted only after the critic's re-run; a refused row holding the stage through X3): both err toward "not proven" or a debt. Adversarial inputs that stay caught: an agent-written output showing passes for a failing test; a recorded test that does not exist; `run --command` of a canned file; a re-run row from a forged critic env; a new red whose row was refused beside an older green; an artifact changed after the refusal.
- test: `factory/tests/test_run_tests.py` one table, strongest first: record road and the re-run list (`obtained_by`, `command_from`, `--rerun-of` same/differs/unknown) | frame 1 AR-7, T5; refused row -> artifact kept, `bind.yaml`, exit 3 | О4; runner forms (fixture outputs of two runners as data) and a runner in no row -> `unknown`, run counted | axis 3, ruling Е; `--report` kept byte-equal | ruling Е; empty, huge, non-UTF-8, timeout from the key | AR-28, Л, К; executable_where and its door; capture/attach, kind `other:` | P26, Д; battery on runner output | rule 11.

**P7 -- part 3b, C4-8 body (heading, id and `amended by` line unchanged).** Old: "- Delivers: `export_md.py --story <id>` writes" ... "plan 1.8, V29; frame 2a `links`." New (nine lines):

- Delivers: no tool (plan spec-walk decision 3, ruling З: `export_md.py` leaves). Cases and bugs are written by the delivering performer in the form taken (C3-5: the person's word, else the project's case or bug template found, else the default forms `export-cases.md`, `export-bugs.md`, whose items keep the many-to-many view both ways) at the destination of key `accept_target` (C3-7; default `md` under `delivery/md/`, the local preview). This card holds the delivery contract those results meet (seams О2, T4): one `delivery` row per item and destination through `record.py` (C3-1 fields `item`, `target`, `path` or `receipt`, `form`, `state`, `permission`, `recheck`); receipts and the re-check before a retry as C3-7 says; a re-delivery of a changed local file is a `revise` with the new sha256.
- owns: none -- a contract card; its data and tests live in C3-1 (`delivery` fields, `test_record.py` K12, K13), C3-5 (default forms, `test_docs_build.py`), C3-7 (`delivery-targets.yaml`).
- deps: C3-1, C3-5, C3-6 (`accept_target`), C3-7; X5.
- keys: K1 three items to one outward target -> three rows: `confirmed` with its receipt, `unknown` with its attempt, `refused` with the destination's answer (C3-1 K13); K2 the `unknown` item re-checked and found -> a revise to `confirmed` with the found receipt, no second write; K3 a test linked to two obligations appears under both in the default cases form, once in its reverse index (C3-5 default-form test); K4 stale and superseded rows never delivered.
- edges: no checks or no bug drafts -> the cases or bugs text says so in the form taken, nothing invented (AR-23); `md` and a project folder inside the granted roots are not outward (C3-7): no permission asked, X5 untouched; any other target -> X5's permission for each item; a check with no obligation -> listed as such in the cases text (G3.3's debt stays the gate's); the destination unreachable -> the local preview kept, the item undelivered with its reason, the rest of the work goes on; comparison and night -> `md` under the clone only, no outward item (ruling Ж).
- project differs: case and bug form -> the project's template, else the C3-5 defaults; destination -> `accept_target` (word or found way), else `md`; which results are delivered -> the person's word or the project's way (C3-7); receipt form -> whatever the destination answers (an id, a link, a key), kept as said.
- free agent: no -- a free agent writes cases and bugs where and how the project keeps them and, after a hung publication, looks before posting again; the factory does the same and keeps one row per item, so the person sees what landed, what was refused and what is unknown.
- third question: `export_md.py` -- neither gate, safety nor helper; leaves (decision 3); its items stay as C3-5 default forms.
- test: none -- a contract card; witnesses: `test_record.py` K12, K13 (C3-1), the C3-5 default-form test, and the phase-5 manual walk of the three-item publication (О2 acceptance).

**P8 -- frame section 4, row C4-8.** Old: "| C4-8 | `.md` export of cases and bugs | 4 | `f/tools/export_md.py`, `f/tests/test_export_md.py` | P3b |" New: "| C4-8 | `.md` export of cases and bugs | 4 | none -- contract card (C3-1 `delivery`, C3-5 forms, C3-7) | P3b |"

**P9 -- part 3, C3-1 Delivers, `delivery`.** Old: "in place of `path`, and no `sha256` (S3);" New: "in place of `path`, and no `sha256` (S3); a `delivery` row is per result item and destination (О2): `item` (what it delivers: a record row id or `doc:<id>`), `permission` (the X5 permission row of an outward write), `state: written|confirmed|unknown|refused` (`written`: a file at `path`; `confirmed`: with `receipt`; `unknown`: sent with no settled answer, with `attempt` (what was sent, when, by which tool) and no receipt; `refused`: with `why`, the destination's answer), `recheck` (what the destination showed when re-checked, C3-7); a later outcome for the same item and destination is a `revise` of its row, so each earlier state stays in history;"

**P10 -- part 3, C3-1 CLI.** Old: "`empty --section --kind --stage`; `check`." New: "`empty --section --kind --stage`; `check`; `bind <artifact-id>|--all` (О4): reads `<story>/runs/<artifact-id>/bind.yaml` (C4-4), re-hashes the artifact and, when the hash matches and the inputs still apply (its checks and obligations live; the build identity equal to the stage's live one when recorded), adds the kept batch once, its rows carrying `bound_late: <capture time>`; otherwise adds one `findings` row naming the gap (`artifact`, the kept path, why: artifact missing, hash differs, or which input changed) and no result row, so the obligation's debt stays (G4.2) until a new run, evidence or reason; either way `bind.yaml` is then removed (its content is in the row); a live row already naming that `artifact` -> no-op, named; the record still refusing -> nothing written, exit 3, door `record.py bind <artifact-id>`."

**P11 -- part 3, C3-1 edges.** Old: "`stale` of an already stale row -> no-op, named;" New: "`stale` of an already stale row -> no-op, named; a `runs` or `evidence` row naming an `artifact` a live row already names -> that row a no-op, named, the rest of the batch lands (a retry after a lost answer never doubles a run); a refused or untaken row whose artifact is on disk -> the artifact kept by its tool with `bind.yaml` (C4-4), `bind` lands it once or writes the gap; a refused write never counts as a written row (О4);"

**P12 -- part 3, C3-1 keys.** Old: "K11 `about: knowledge:KN-1` accepted, an `outcome` outside its enum refused." New: "K11 `about: knowledge:KN-1` accepted, an `outcome` outside its enum refused; K12 `bind` of a kept artifact with a matching hash lands its rows once, a second `bind` is a no-op, a changed hash writes the gap row and no result; K13 `delivery` rows for three items of one target -- `confirmed` with receipt, `unknown` with attempt, `refused` with why -- each accepted, a `state` outside its enum refused."

**P13 -- part 3, C3-1 test.** Old: "delivery sha256, knowledge outcome | rulings Д, Л, S3, X7;" New: "delivery sha256, knowledge outcome | rulings Д, Л, S3, X7; delivery item states, `bind` and the artifact no-op | О2, О4;"

**P14 -- part 3, C3-7 Delivers.** Old: "records a `delivery` row per result through `record.py` (`target`, `path` or receipt, `form`; `sha256` by `record.py add`; fields per C3-1)." New: "records a `delivery` row per result item and destination through `record.py` (`item`, `target`, `path` or receipt, `form`, `state`, `permission` for an outward write; `sha256` by `record.py add`; fields per C3-1, О2)."

**P15 -- part 3, C3-7 edges.** Old: "The report gives each result its destination, actual receipt or reason it was left undelivered. After an ambiguous write, reconcile at that destination before retrying." New: "Receipts (О2): each item at each destination has its own state, never one row for a batch: confirmed by the destination -> `confirmed` with its receipt (its id or link); sent with no settled answer (a create that hung, a timeout) -> `unknown` with the attempt; closed by the destination (no rights, rejected) -> `refused` with its answer; nothing is shown as delivered unless `confirmed` or `written` (AR-27). Before any retry of an `unknown` item the performer re-checks that destination with the project's authorized tool (searches for what it sent) and revises the row with `recheck`: found -> `confirmed` with that receipt, no second write; proven absent, or the destination's own safe retry -> a new attempt under the item's permission (X5); the check impossible -> stays `unknown`, no retry, named in the report with what would settle it. The report gives each item its destination and state, receipt or reason. Acceptance: one publication confirmed, one hung after create, one closed by rights -> three rows, three states, the hung one re-checked before any retry."

## 3. Ruling table (one row per inventory row)

t-9212 unless named; "Cl" and "(x)" are the scout's columns.

| # | inventory row | ruling | kept / changed / left: why |
|---|---|---|---|
| 1 | C4-4 Delivers (run) `--command|--key test` R (d) | Е | kept: the project's command is the door; `command_from` added for the re-run list (T5) |
| 2 | C4-4 raw output `<story>/runs/<run-id>/output.txt` I (e) | И | kept: internal run folder (frame 2a Places); read by search, advice only (L-114) |
| 3 | C4-4 summary: first matching `runner-forms.yaml` row, else unknown R (b) | Е | changed: a helper, never a condition of writing or counting; unknown -> the critic judges at G4 (applied p1c axis 3) |
| 4 | C4-4 summary: raw output only, no report-file field R (e) | Е, А | changed: `--report <path>` on `run` and `record` keeps any project report file byte for byte with sha256, never parsed (P27) |
| 5 | C4-4 `record`: a run by another road R (d) | Е | changed: counted with `obtained_by` and put on the critic's re-run list (T5, L-114) |
| 6 | C4-4 results `green|red|not_reached|setup_stopped` I (e) | И | kept: internal states (plan V19); the project's outcome words may stand in documents (C3-5) |
| 7 | C4-4 prints at most 20 lines I (e) | И, Л | kept: the owner's note keeps the 20-line print; it is tool stdout to the agent with the raw kept whole; an advice line added, never a refusal |
| 8 | C4-4 `executable_where`: not run P (a) | AR-9 | changed: door named -- a run made at that place enters by `record`; still listed in Left to you |
| 9 | C4-4 edge: over 100 MB, summary from the last 1 MB R (b) | Л | kept: content kept whole; the bound limits only the helper's parse and is named |
| 10 | C4-4 edge: 0 bytes -> `unknown: empty output` R (c) | AR-28 | kept |
| 11 | C4-4 edge: non-zero, no parse -> `red: unknown cause` R (c) | AR-28, Е | kept; the critic judges the cause at G4 |
| 12 | C4-4 edge: exit 0 with failed tests -> follow the summary R (c) | Е | kept, discrepancy named; "the critic judges against the raw output" added |
| 13 | C4-4 edge: timeout default `test_timeout_s` (data, 1800) P (d) | К | changed: key `test_timeout_s` through `knowledge.load` (C3-6 row, default 1800), `--timeout` over it |
| 14 | C4-4 evidence `--kind screenshot|text|file`; `--phase before|after` R/O (e) | Д; И | changed: kind gains `other:<words>`, never refused; phase kept closed: the record's own before/after pairing |
| 15 | C4-4 evidence: capture command of key `commands.screenshot` R (b) | Е | kept and widened in words: any project capture tool under that key (the key id is C3-6's, unchanged) |
| 16 | C4-4 evidence stored at `<story>/evidence/<id>` I (e) | А | changed: key `evidence_place` (S2), the old folder its default (p1a C4-4) |
| 17 | C4-4 `attach` not counted by G4.2 P (b) | Е, P26 | kept: hard by the plan's "what stays hard" table |
| 18 | C4-4 K4: no capture command -> executed by agent, no evidence P (b) | Е | kept: the honest reason (N8) |
| 19 | C4-8 Delivers `delivery/md/cases.md` O (e) | А, decision 3 | changed: the tool leaves; `md` under `delivery/md/` stays the default destination, the performer writes |
| 20 | C4-8 template `export-cases.md` O (e) | А, decision 3 | changed: a C3-5 default form (applied); the project's template first |
| 21 | C4-8 `bugs.md` by `export-bugs.md` O (e) | А, decision 3 | changed: as row 20 |
| 22 | C4-8 per C3-7 row `md` O (e) | А | changed: destination by key `accept_target` (word or found way), else `md` |
| 23 | C4-8 edge: no checks -> "no cases recorded" O (b) | А, AR-23 | changed: said in the form taken, no fixed wording |
| 24 | C4-8 edge: `md` not outward, no permission P (e) | X5 (safety) | kept: C3-7's one outward test; any other target -> permission per item |
| 25 | t-9213 A27 C4-8 row "nothing (the report is `.md`)" O (e) | А | kept: still true, C4-8 has no tool; A27's text is p2f's, no change asked |
| 26 | t-9213 A27 amends C4-4: `runner-forms.yaml` rows the measuring project needs R (d) | Е | kept: rows are help, never a condition (P1); A27's text is p2f's |

## 4. Third question (ruling З), per factory tool these cards own

- `run_tests.py`, `evidence.py`, `runner-forms.yaml` (C4-4): the `third question` line of P6 (helper, stays; owner-kept for P26, stays unrelaxed; data of the helper).
- `export_md.py` (C4-8): leaves (decision 3), P7.
- Named, not owned here: `record.py` (C3-1) gains `bind` and the artifact no-op; its third question stays "a helper of the record form" (applied C3-1 text).

## 5. Amend lines of brief section 3, taken

- p1a C4-4 (evidence under `evidence_place`; the 2a heading stays): P2; frame 2a untouched.
- p1a C4-8 (the tool leaves; frame row Owns follows the body): P7, P8.
- p1b C4-4 (`test_timeout_s`, `evidence_place`, both through `knowledge.load`): P1, P2, K9.
- p1c C4-4 (`test_timeout_s`; runner forms a helper, F5; `evidence_place` and the project's capture command): P1, P2.
- L-114 note 08:33: P1 second line; the base finding goes to the owner as F1; the texts in other writers' cards as F2.
- L-114 note 08:37: P1 (20-line print kept, advice to read by search, advice to redirect before `record`); the test-code craft page line as F4 (C2-4 is phase 1's file).

## 6. Edges with invariants

- Project-tool run recorded with `obtained_by` -> counted (AR-7); the critic re-runs at least one of its tests at G4 (T5); none counted -> "not proven" (AR-27); invariant: no agent-supplied result stands alone. P1; gate text F2.
- Raw output whole, read by search, never a refusal (Л; L-114). P1, P5.
- Evidence saved, row refused -> artifact kept with `bind.yaml`; `bind` re-binds once or writes the gap; X3 holds the stage meanwhile (О4); invariant: a refused write is never a closed stage (AR-28, AR-14). P2, P10, P11.
- Confirmed, hung after create, closed by rights -> three rows, three states, the unknown named, the destination re-checked before a retry (О2); invariant: nothing shown delivered unless confirmed (AR-27); X5 per item. P9, P14, P15, P7.
- `export_md.py` leaves (decision 3); one road for cases and bugs (performer, C3-5 forms, C3-7 destination). P7, P8.
- Comparison and night: same roads, no outward item (Ж). A report file of any form: kept, never parsed (P27, Л). P1, P5, P7, K6.

## 7. Readers of every touched file

Files this draft changes: part 3b (C4-4, C4-8 bodies), part 3 (C3-1, C3-7 passages), frame (section 4 row C4-8). Lead's fact: code readers of the spec files are `forge/board/plan.json` and `forge/refs.json` (`dispatch.py context --all --owns <spec files>`): ids, titles and headings stay -> unchanged. `forge/board/check_coverage.py` reads `^### <id> ` headings of `*light-factory-spec*.md`: no heading changes, this draft adds none -> unchanged.

Factory files named (none exist yet: `ls factory` = RULES.md, data, the Lead's fact); their readers by the cards:
- `runs` fields `artifact`, `reports`, `command_from`, `rerun_of`: `exit_check.py` G4.2 (unchanged), G4.5 (changes by F2), X3 via `world.py` (unchanged: it already compares run folders with row paths; `reports` named in the row keep X3 quiet); `critic.py` (changes, F2 to p2a); `docs_build.py facts` Not proven (changes, F3); `dashboard.py` (unchanged).
- `record.py` `bind`, artifact no-op, `delivery` fields: this draft (C3-1 passages); `exit_check.py` X5 (unchanged: per-item rows carry `permission`, the check's meaning holds in every state), D1 (unchanged: reads `target: person` rows, `path`); `docs_build.py facts` "Goes outward" (changes, F3); `context.py` destination per result kind (unchanged).
- `export_md.py` mentions in other cards: A25 (part 5, p3a), A26 (part 6, p3b), A28/A29 (part 8, p3c), A31-A35 (part 10, p4): change in those streams by decision 3 (class rule; p1a section 5 A25 row) -- no fork; C4-10 draft (p2c) and the A37 draft (their streams).
- T4 citers: C4-9 (p2c), A28, A29 (p3c) cite C3-1/C3-7 as written here. T5 citers: A25 (p3a), A34 (p4) cite P1's second line; A34's "never rerun a green the record holds" needs F2's exception.
- `amended by` line of C4-8 (A25): left as is; if p3a drops A25's C4-8 amend, the phase-5 map update strikes it.

Blind spots (critic.md readers-search line): Grep -i `light-factory-spec|export_md|run_tests|evidence\.py|runner-forms|delivery-targets|record-schema`, glob `{forge,factory,.claude,measure/tools,.github}/**`, main checkout -> 584 hits, 100 files; in `READER_ROOTS` less `RECORDS`: `forge/board/plan.json` 97, `forge/refs.json` 12, `forge/board/check_coverage.py` 1; `factory/`, `.claude/`, `measure/tools/`, `.github/` 0; `CLAUDE.md`, `AGENTS.md` 0 (separate Grep, same pattern). Positive control: the same call listed the spec hits (part 3b 9, part 3 15).

## 8. Small choices closed

- Frame X5 row text unchanged: it reads every outward `delivery` row for a permission; per-item rows keep that meaning; an `unknown` or `refused` attempt was still an outward write and still needed it.
- A retry of the same item uses that item's permission row; no second question.
- `bind.yaml` lives under `<story>/runs/<artifact-id>/`, never in a project folder (evidence may sit in a project folder; no working file goes there, as p1a's facts path).
- Artifact id = the tool's own id (run id, capture id), not a record row id (row ids exist only after the lock).
- Exit codes: 3 unbound (door `record.py bind`), 4 evidence lost.
- `--phase` stays `before|after` (record pairing); `--kind` opens with `other:`.
- One re-run per agent-road run, the test picked by the critic (F1 (a)); a `--key test` run is not on the list (the key carries its source; the critic reads it at G4.C).
- C3-1 keys K12, K13: if p2c's C3-1 passage (T1) also appends keys, the Lead numbers them in apply order; P12 and P13 quote different text from p2c's field list.

## 9. Reading trail

- Brief sections 1-5; plan "Что меняется" (А-Л, tools table), "Развилки первой фазы" 1-10, "Что осталось" item 3; manual review "Открытые стыки" О2, О4 and the "Предложение общей архитектуры" bullets; work list record L-114 history 08:33 and 08:37 (`forge/worklist.yaml`, read whole record).
- Inventories: t-9212 rows of C4-4, C4-8 and its summary; t-9213 rows "A27 C4-8 row", "A27 amends C4-4"; tools table rows `run_tests.py`, `evidence.py`, `export_md.py`, `record.py`, `critic.py`, `world.py`.
- p1a section 5 rows C4-4, C4-8 and the phase-1 siblings note; p1b section 5 C4-4 bullet; p1c section 5 C4-4 bullet and axis-3 line; seams S2, S3 lines.
- Worktree: part 3b C4-2, C4-3 head, C4-4..C4-8; part 3 C3-1, C3-4, C3-5, C3-6 key table, C3-7; part 2b C2-4; frame section 3 rows X1-W1, 2a Places/Sections/Row/writer, section 4 rows C4-4, C4-8; part 10 A34 rerun lines (Grep); `factory/RULES.md` Universality.
- Measured (Grep, worktree): each Old quote of P1-P15 -> one matching line; `export_md` across spec files -> part 3b 3, part 5 2, frame 1, part 10 5, part 6 1, part 8 1; `READER_ROOTS`, `RECORDS` read in `forge/tools/dispatch.py`; `check_coverage.py` heading regex read.
- Not measured: `wc -c` of this file and `refs.py check` (no shell): estimate, not verified -- about 37,900 bytes (summed from Grep line-length counts `^.{100k}` and the 49 lines holding Cyrillic); the Lead runs `wc -c forge/specs/20261208-spec-walk-p2b-draft.md` and `python -B forge/tools/refs.py check`.

## 10. Forks

**F1 -- for the owner (L-114 note 08:33).** Finding at the base: the applied cards leave the intact green of a `record` run on the agent's word -- C4-2 probes each autotest on a broken product (that shows the test can fail, not that the recorded pass happened), G4.C is the critic reading, and A34 says "never rerun a green the record holds". Options: (a) recommended, as drafted in P1: the critic re-runs at least one test of every agent-road run on the intact tree; cost: one test run per recorded run at G4; residual: a fabricated result for a test the critic did not pick inside a multi-test run. (b) the critic re-runs every test of every agent-road run; cost: a second full run of those suites (long suites double their wall time at G4). (c) probe only, the limit written in C4-4; cost: none; the gap stays.

**F2 -- texts in other writers' cards, for the Lead to route (needed for F1 (a) to be counted, not only asked).**
- Frame section 3 row G4.5 (phase-1 file), New: "| G4.5 | after critic: each autotest has a probe and each agent-road run (C4-4) a counted critic re-run of one of its tests (missing: `critic.py` for those only, F8); `survived` or a re-run that differs = finding; `impossible` or rounds spent = "not proven" to the report | probes, runs | data | presence | not proven |".
- C3-3 predicate list (phase-1 file): "`probe_per_autotest` also reads `runs` (`obtained_by`, `command_from`, `rerun_of`, the `by` launch event) per C4-4" (predicate count unchanged).
- C4-2 Delivers (p2a), after "G4.5 unmet ->" sentence: "Re-run (C4-4, T5): for each agent-road run the critic runs at least one of its tests on the intact tree, `run_tests.py run --rerun-of <run-id>`, before its probes."
- A34 (p4): "never rerun a green the record holds" -> "never rerun a green the record holds, except the one re-run C4-4 asks for an agent-road run".

**F3 -- C3-5 facts (phase-1 file), for the Lead.** "Goes outward (per result kind, C3-7)" -> "Goes outward (per item and destination: state, receipt or reason; C3-7, О2)"; and "Not proven" also lists agent-road runs without a counted critic re-run (C4-4). Option (b): leave facts as is and let the critic find these by reading the record (cost: an unknown delivery can miss the report; against AR-27). Recommended: the text above.

**F4 -- C2-4 `test-code` page sentence (part 2b, phase-1 file; L-114 08:37 names the page).** Append: "Run output: read the raw output by searching for a test name, not whole; a run by the project's own tool goes to a file first (`<cmd> > out.txt 2>&1`), then `run_tests.py record` (advice, never a refusal; L-114)." Option (b): only the tool's print and help carry it (P1); cost: the agent meets the advice after the first output already went through its context.

Brief observation (no fork): brief section 2 names "t-9213 C4-4, C4-8" rows; they are A27's rows about these cards (p2f's card) -- ruled here as rows 25, 26, A27's text left to p2f.
