# Free-request cut of spec 1b: transcript capture, the Cost tab, the page (L-440AMX phase 1v, free request only)

Brief: dispatch t-10562LOQ (scratchpad `pk-1/d65.brief.md`). Base: spec 1b `forge/specs/20261213-dashboard-cost-capture-spec.md` (part B) and `-spec-cards.md` (part A, pairs m1-m36), seams `forge/specs/20261213-dashboard-seams.md`, plan v5 `forge/specs/20261213-dashboard-carry-plan.md`. Measured state: scout digest `forge/specs/recon/20261219-t-10558LOQ-free-request-spend.md`; the dispatch's `facts:` lines.
designer: this file (t-10562LOQ). manifest-skip: `forge/specs/20261213-free-request-ticket-spec.md` -- 1a's text is a non-goal; read through the scout's Q3 and 1b's seam paragraph only. manifest-skip: carry L-430PKP -- skipped by the brief (re-cut of an accepted spec).
Not in scope: the story flow (owner's word W-656LOQ "Пока флоу стори не строим. Доделываем онбординг, свободный запрос, безопасность, дашборд ...", W-657LOQ, both kind `word`, scope factory, `forge/owner-words.yaml`); Testing and Factory tabs; 1a's text; code. Every 1b clause not named "defer" below is built by a node of this cut, or named dropped with its reason.


## Lead's rulings on the forks (decided by the Lead, until the owner's word; the draft was split by the Lead at section 4 for the 40,000-byte cap, text unchanged)
- Q1 (a) REACH-FORWARD, as recommended. Q2 (a) N2b, as recommended. Q4 (a), as recommended. Q5 (a) N9 deferred. Q6 (a) rename. Q7 (a) line-disjoint, owns re-checked at each dispatch.
- Q3: the Lead's ruling (a) is WITHDRAWN (plan review t-10566LOQ F1): its premise was false. `install/swap.go::createIgnore` ignores only `/factory/`, `/factory.*/` and `/install.json*`, so `requests/journal.jsonl` and `free/<id>/stages.jsonl` reach git with their USD cost today, against W-561AMX. That is a defect of built code, put to the owner as its own record; Q3 waits for her word, and node NM is drafted as written in (b), dispatched only on her answer.
- Part B of this draft: `forge/specs/20261219-dashboard-free-cut-draft-b.md` (sections 4-9).

## 0. Contradictions found in the brief and its carriers

1. Scout Q1: stage rows "carry no wall-clock field". The carrier says otherwise: `factory/tools/free/state.go::writeRow` stamps `at` (UTC, RFC3339Nano) on every row lacking one, and `state.go::timing` reads it. Not load-bearing here (bounds come from the journal); named so no node builds on it.
2. 1b N1 owns `factory/craft/host-profile.md`: no such page (Glob `factory/craft/*`: 21 pages, none on profiles; the same Glob lists `manual-pass.md`). Dropped (section 2).
3. F7 against built code: `stage_session` carries `cost` (the harness's `total_cost_usd`, USD) in `<work_root>/requests/journal.jsonl` (`journal.go::event.Cost`) and in `free/<id>/stages.jsonl` (`run.go::call`, row `sr`). Frame F7, part2/part3 Common: "no money figure in a factory file"; W-561AMX: money never reaches the project repository. 1b's N4 money grep is red on today's code. Fork Q3.
4. `factory/data/knowledge-keys.yaml` names `dashboard` a pending reader (`C4-6`) of `marathon_minutes`; `factory/tools/rows/walk_data.go::walkPending` reports "reader dashboard is built; drop its pending mark" once `factory/tools/dashboard/*.go` exists. Fork Q6.
5. The brief's bound list omits `free_refile` (relabel). On the launched road `path_end` is written by the runner (`free/save.go::pathLine`, `closeAnswer`, reached from `run.go::saveOnce`) while the caller's turn goes on. Fork Q1.
6. The brief names `host_adapter` as shared. Measured: also `journal.go`, `cmd/factory/main.go`, `claude-code.yaml`, `codex.yaml`, `hook-points.yaml`, `knowledge-keys.yaml` (draft `forge/specs/20261219-free-road-safety-draft.md` N1, N3, N4; `forge/specs/20261219-free-request-quality-draft.md` Q6; L-463PGG open). Section 7, fork Q7.
7. `local/json.go::DecodeJSON` calls `DisallowUnknownFields`: a profile row or a journal field is never "additive". Its struct field lands in the same commit, and an older binary skips a newer line.
8. `turn_unit` (1b N4 "turns by `turn_unit`", C4-6 K7): Grep `turn_unit|doc_language|transcript` over `factory/` non-test: `turn_unit` 0, `transcript` 0, control `doc_language` 1. Turns are deferred (section 2).

## 1. Frame

**Goal.** One page of the old look with the Cost tab for free requests: per ticket, each free request's time, tokens and list price, read from the session transcripts the request journal names; launched stage sessions, harness subagents, `no ticket`, reconciliation. Story stage rows come later with the story flow (W-656LOQ).

**Today's bounds** (carriers read by me; fields from `journal.go::event`):
- `free_start` {at, session, request `r-<hex>`, ticket, ticket_by}. Writer: `factory free start` -> `journal.go::Start`. Its stdout prints `request <id> started` (`assignments.yaml` row `part_ticket`).
- `free_refile` {at, session, request, ticket | about}, last wins. Writer: `factory journal refile` (`commands.go`).
- `path_end` {at, session, end `e-<hex>`, request, story, path_file}. Writers: `factory collect path` prints `path end <id>` on stderr (`collect.go::finish`); the runner's save in `factory free run` (launched road) and in `factory free next` (led and solo roads: `next.go` -> `run.go::stages` -> `saveOnce`) prints no id.
- `stage_session` {at = launch end, session, request, stage, cost, duration_s}. Writers: `run.go::call` (the child's session from the result line, `launch.result.session`) and `run.go::killedLaunch` (`killed:<stage>/<group>/<attempt>`, cost `unknown`; L-503LOQ).
- Session value: `host_adapter.Session` (profile `session_id_from`: claude-code `env:CLAUDE_CODE_SESSION_ID`, codex `env:CODEX_THREAD_ID`), set in `cmd/factory/project.go`; else `journal.go::session` -> `printed:<id>`. The runner inherits the caller's environment (`free.go::spawn` sets no `Env`), so its `path_end` carries the caller's session. `estimate, not verified` live: N8 reads one launched request's `path_end.session` against its `free_start.session`.
- No token count anywhere (scout Q1; `launch.go::Call` doc "tokens and turns are not (B-17)").

**What replaces 1b's launch events.** 1b's `launch` event {story, stage, group, attempt, child `session`, `caller_session`, `tokens`} is replaced by `stage_session`. Its `request` replaces story and `caller_session`: a launched child belongs to the request it names, never to its caller's timeline. Its `stage` stays. Its `at` is an END bound on the child's own timeline. Group and attempt live only in `stages.jsonl` and the killed id, so they are not shown (small choice). `tokens`: fork Q2.

**Variety walk** (frame section 1):
- axes 1, 2, 3, 4, 5, 7, 9, 12, 13: variety: none -- no command, surface, test root, readiness, source, stand, stop or onboarding value is read.
- axis 6: held by key -- the page is a view for a person, never a project document; place: the work folder (`dashboard.place`); ticket form: as `free_start` stored it.
- axis 8: held by table|role -- profile rows `transcript` (N1), `launch.result.session` (built), `launch.result.usage` (N2b, Q2), `session_id_from` (built, read only through `host_adapter.Session`). Unknown -> `unmeasured: <why>`, never 0. No profile id -> `printed:<id>` and the transcript search. An unknown harness's rows are assembled at the profile step (C4-13, unbuilt) and proved by the `transcript` point (N1b).
- axis 8': held by table -- both free roads alike: launched (stage sessions by `stage_session`) and led/solo (the caller's timeline and harness subagent files), one capture. narrows: the story's code launch and agent-led story path (owner's word W-656LOQ, `forge/owner-words.yaml`); the residual is named in section 4 ("Deferred").
- axis 10: held by key -- labels are `dashboard.yaml` `labels` rows read through `doc_language`; v1 holds `en`, another value shows English and says so. narrows: no non-English labels in v1 (plan v5).
- axis 11: variety: none -- stage 4 groups are the story's; a launch shows its stage.

**Invariants touched** and the change check each demands (in the DoD of the node named):
- P18 (frame; RULES Measurement and money): (a) request rows + `no ticket` = by agent = by session, both shown (N2); (b) per Q2 (N2b, N2).
- RULES "A story's spend is the sessions its own journal names": only sessions the request journal names are read. 1a's line edit (add "the request journal") is unapplied and stays 1a's (non-goal). Check (N2): Grep of `factory/tools/dashboard` for a file read other than through `journal.` and `hostadapter.` = 0.
- AR-27, AR-28, RULES "An unknown is never reported as a fact": every unknown-form, unknown-field, non-neutral, unread-line, killed, no-rate and absent-file row reads a named word, never 0 (N1, N2, N3).
- AR-5, C1-2 (one `host_adapter`, no harness name in code): C1-2 counter over `factory/tools/dashboard`. Grep `factory/tools` non-test for `session_id_from|SessionIDFrom` outside `host_adapter` = 0, positive control in `host_adapter` > 0 (N1, N2).
- RULES "A fact with a reader function is read only through it": transcripts only through `hostadapter.ReadTranscript`. Journal events only through journal's exported reader. A session's harness cost by `journal.go::bestCosts`, never a second max rule. Check: Grep `requests/journal` over `factory/tools` non-test = `journal.go` only (today: 2 hits, both `journal.go`); Grep `ReadTranscript\(|Transcripts\(` outside `host_adapter` and `dashboard` = 0 (N1, N2).
- RULES One artifact, one writer: folder and `.gitignore` creator `dashboard.place`; page `dashboard page`; correction `dashboard rate add`; package list `price.py ship`; journal events the `journal` package. One test per writer (N3b, N4, N6, N7b).
- D-41 (no gate reads the journal): Grep `factory/data/gate-rules.yaml` and `exit_check` for `dashboard` = 0 (N4).
- F7 money place: N4's grep of every file the factory writes outside `<work_root>/dashboard/`, as Q3 rules.
- RULES Contracts (a parsed stdout carries nothing else): `factory collect path` stdout and exit byte-equal with and without the end build (N6).
- RULES Measurement, P11 and W-559AMX: N8 counts model tokens added (0), bytes printed for accounting (0 added), and the wall time the end build adds at a path end (at most `end_build_cap_s`).
- RULES Writing factory code: standard library, JSON-syntax data. A new subcommand is a row of `cmd/factory/main.go::commands` plus its `forge/mechanisms.json` row (N4). Data row and struct field in one commit (section 0 item 7).
- RULES Continuity ("every field read has a producer"): `transcript` rows -> N1 (claude-code), codex `unknown` until N8. `tokens` -> N2b (Q2). `doc_language` reader row -> N4.
- RULES Changing the factory: each node's report walks the RULES sections it touches.

**project differs:** harness and transcript -> its profile rows; none -> `unmeasured: <why>`. No profile session id -> the printed id and the search. Currency and her own rate -> her correction row (`dashboard rate add`), labelled "project rate"; a currency mix -> per-currency sums. Label language -> `doc_language` (English shown, said). VCS git -> the dashboard folder ignores itself; another VCS or none -> nothing written for it, the place printed once. Time caps -> `dashboard.yaml` data rows. Page look, view ids, file names -> n/a -- package-internal.
**free agent:** no -- a free agent counts nothing about itself. This adds 0 model tokens and no step to any agent. The end build runs inside commands the agent or the runner already runs, at most `end_build_cap_s` (5 s) at a path end, measured by N8. The free request is the first and only road served here.

## 2. Clause ledger: 1b -> this cut

Keep = built as 1b says. Today's name = built under the Go name given. Defer = story flow (W-656LOQ) unless another reason is given.

Frame (1b section 1):
- Goal: keep, narrowed to free requests; story stage rows defer.
- Seam with 1a: keep with today's names. The three kinds are built (`journal.Start`, `refile`, `PathEnd`). `journal.session_identity` = `journal.go::session` + `host_adapter.Session`. `journal.resolve_ticket` = `journal.ResolveTicket`. 1b's added writers (`exit_check` line m21, `story_start` m35, `caller_session` m36): defer.
- Axes: section 1 walk. `result_session` -> today's name `launch.result.session` (built). Axis 8' story roads: defer. Axis 11: defer.
- Invariant lines: all keep (section 1). Dropped: the per-writer Grep `journal.session_identity(` (this cut adds no line writer).
- project differs, free agent: keep, reworded to today's writers.

Capture model (1b section 2; this cut's text in section 3):
- SESSIONS READ: keep with today's names (request journal only; story journals defer), plus the `killed:` form.
- TRANSCRIPT: keep. Printing commands today: `factory free start` (`r-`), `factory collect path` (`e-`). Exit line, story start, launch ids: defer.
- READ, DEDUPE: keep verbatim.
- BOUNDS: `free_start` start and `path_end` end: keep. `free_refile`: keep. REACH-BACK: keep. Harness subagent rules: keep. The launch start bound in `caller_session`: replaced (section 3). `exit_check` end bounds, `story_start`, route-stage labels, JOINED spans, a child's own exit lines: defer.
- OPEN WORK, TIME: keep; a launch also shows its harness `duration_s`. PRICE: keep. RECONCILIATION: (a) keep (stage-row term 0); (b) per Q2.

Card pairs (N0, part A): m1-m36 keep, applied as written: the cards carry the whole accepted design, and what a node builds is ruled per node. Order against 1a: Q4. Pairs this cut builds: m1-m4, m7, m8 (less `--out` rows), m9-m12, m15-m20, m22 (with today's writers), m23-m34. Design text only for now: m5, m6, m21, m35, m36 (story); m13, m14 (C4-7 export, Q5).

Nodes:
- N0: keep (Q4).
- N1: keep: rows `transcript`, `Transcripts`, `ReadTranscript`, tests. Today's name: `result_session` = `launch.result.session`, and the launch parse already returns the session (`launch.go::results`). Split to N1b: probe point `transcript` and its `hook-points.yaml` row (Q7). Dropped: `host-profile.md` paragraph (section 0 item 2; the m16 card text carries the row's meaning until the C4-13 assembly step is built).
- N2: keep with a free world. Story A, story B, the flow begun from a free request: defer. `out.go` terminal views and `--out requests`: defer (Q5). `reconcile_test.go`: keep per Q2.
- N3: keep; `rate add` split to N3b (it calls `dashboard.place`, born in N4).
- N4: keep. "By ticket" holds request rows and `no ticket`; stage rows defer. Turns by `turn_unit`: deferred, no row exists (section 0 item 8); the column reads `turns: not measured (no turn_unit row)`.
- N5: keep.
- N6: m21, m35, m36 and their tests: defer. m22 END BUILD: keep with today's writers (`factory collect path`, the runner's and `free next`'s save).
- N7: keep `ship`, `--check`, `add-rate` -> `ship`, the CI job, the size_ratchet view counter (split N7a, it must precede N4), mechanisms rows, tests. `--run --requests`: defer (Q5).
- N8: keep, as a free pass (N8 card).

Success (plan v5): 1 keep for "two free requests about one ticket, one with no number; `no ticket` 0" (Q1), stage rows defer; 2 defer; 3a keep; 3b Q2; 4 keep (0 tokens, MyBooks under 2 s; the 300 B bound is 1a's); 5 keep; 6 keep; 7 keep (Q3); 8 keep; 9 keep.

## 3. Capture model of this cut

1b section 2 holds verbatim except these clauses:
- SESSIONS READ: only sessions the request journal `<work_root>/requests/journal.jsonl` names: `session` of `free_start` and `path_end`, `session` of `stage_session`. Read through journal's one exported reader. Forms: a profile id or `printed:<id>`, matching `(printed:)?[A-Za-z0-9._-]{1,128}`; `killed:<stage>/<group>/<attempt>` -> that launch `unmeasured: launch killed, session not named`, its `duration_s` shown; else `unmeasured: session id refused`.
- TRANSCRIPT: a printed id is searched only in the tool-result record of the command that wrote its line: `factory free start` (stdout `request <id> started`) or `factory collect path` (stderr `path end <id>`). A `path_end` from the runner or `free next` under a printed session names no id (`journal.go::safeEnd`: request `unknown: no session id`). It is not searched, and the span reads `end unknown: no session id`.
- BOUNDS, caller timelines: start bound `free_start` (its request; ticket = the request's last `free_start`/`free_refile`), end bound `path_end`. A model request at `t` takes the label of the last bound at or before `t` when that is a `free_start`; else `no ticket`. REACH-BACK holds. Q1 rules the tail after a `path_end` in the same user turn. Two `free_start` in one session with no `path_end` -> the second ends the first.
- BOUNDS, launched sessions (replace `launch.session`, `caller_session`): every session a `stage_session` names counts whole (main file plus children) under that event's request. A record at `t` takes the stage of the first `stage_session` event of that session at or after `t`. A resumed session named by two events splits at the first event's `at`, on its own timeline, never across sessions. Records after the last event -> `stage open, until <t>`. A session in two requests' events -> `ambiguous: 2 requests`, unmeasured.
- Harness subagent files of a caller session count whole under the label at their spawn time; a nested child takes its parent child's label; a bound written inside a subagent lands on the parent's timeline (1b verbatim).
- RECONCILIATION (b): Q2.
- Direction of error: attribution toward `no ticket`, `end unknown`, `stage open` or `unmeasured`, never a guessed request or stage; money toward `incomplete` or a range; the port toward refusal.

