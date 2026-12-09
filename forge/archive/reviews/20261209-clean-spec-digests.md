# Clean-spec digests of 09.12.2026: scouts' hand-backs as given

Ten read-only scouts dispatched by the Architect (session 8bd14f5e) for L-204HOU, each over one zone of the spec at commit 7425eb3. Each text is the scout's final message, saved verbatim (scouts write nothing). Section 7 of each report lists clashes the scout saw; line numbers inside are readings of 09.12.2026, not keys.


## t-9963HOU -- frame spec

  Zone: /tmp/claude-0/s/375135407914/scratchpad/l151-clone/forge/specs/20261125-forge2-light-factory-spec.md (read whole, sections 1 to 6). Per the dispatch, section 1 lists sections and phases, not one line per card.
  
  **1. CARDS**
  Frame sections: §1 Frame and invariants; §2 Shared contracts (2a story record, 2b stage and route rows and loader, 2c gate rules and reasons, 2d person documents and question forms, 2e hook points, 2f run measurements, 2g project knowledge); §3 Where judgment lives (gate table); §4 Cards (table); §5 Traceability; §6 Worlds before and after (absent-artifact table, phase seams 6-10).
  
  Phases and card ids (§4 Phase column):
  - Phase 0: C0-1 to C0-5.
  - Phase 1: C1-1 to C1-9.
  - Phase 2: C2-1 to C2-8.
  - Phase 3: C3-1 to C3-8, C4-10, C4-11.
  - Phase 4: C4-1 to C4-9 (C4-8 is a contract card).
  - Onboarding: C4-12, C4-13, C4-14.
  - Leaf, built before its first caller: C4-15.
  Total 45 cards. Order: phases 1 and 2 parallel; C2-8 before phase 3; phase 3 after 1; phase 4 after 2 and 3.
  Built-as: the Owns column of §4 (pages under `f/craft/`, data `f/data/`, tools `f/tools/`, hooks `f/hooks/`). Card bodies sit in other parts, outside this zone.
  
  Routes (2b, C4-1): `story` (default; stages 1-6, gates G1-G6); `onboarding` (stage `onboard`, OB.1, C4-12); `none` (agent-led free request, no stage). Stage ids named in the zone: 1 `sources`; 2 (no id given; G2.1, G2.2, G2.P); 3 `plan`; 4 `tests`; 5 `reds`; 6 `report`. The full stage order is in `factory/data/stages.yaml` and `routes.yaml`, outside the zone.
  
  Gates with a critic: G3.C, G4.C, G6.C (judgment by critic). Critic-linked data rows: G4.5 (critic re-runs of autotests) and D1 at G3, G4, G6 (sha256 must match the critic's last round). Stages 1, 2 and 5 have no critic. Person-stop gates: G1.P, G3.P, G5.P, G6.P, and G2.P (waits on a critical question only). The §3 table has 42 rows in all.
  
  **2. FLOW**
  1. `run_stage.py` takes every move. A stage starts fresh; `context.py` cuts its sections from the record (2b, AR-8).
  2. Stage 1: the performer writes sources, understanding, requirements and questions. Stop G1.P. No critic.
  3. Stage 2: product run and smoke, or "no environment" with an attempt (G2.1); environment facts into knowledge (G2.2). No critic.
  4. Stage 3 `plan`: expectations, checks with level and rung, test plan. Critic G3.C, then stop G3.P. Approval sets `approved_plan_seq`.
  5. Stage 4 `tests`, per requirement group: case author writes cases; test code and runs (`run_tests.py`); evidence (`evidence.py`); manual-pass report per group. Critic G4.C; G4.5 re-runs autotests.
  6. Stage 5 `reds`: red causes, root causes, bug drafts, the `bug_or_not` body. No critic. Stop G5.P.
  7. Stage 6 `report`: test report. Critic G6.C. Stop G6.P before any outward write; then one delivery launch of the report performer.
  
  Exit order at G3, G4, G6: exit rules, then `docs_build.py facts`, then critic, then fix rounds, then after-critic rules, then the stop. Approval moves a stage to `exited`; a later stage stales earlier rows. The state table in 2a has twelve states: waiting, open, refused, in_critic, fix_round, at_stop, held, stopped, exited, stale, shortfall, no_move.
  
  **3. THE PERSON**
  - G1.P, sources and understanding (stop). Step one, `sources_check`: she sees every sources row with its outcome words and answers agree or change. Agree: step two, `approve` on the understanding (answers: approved, fixes, partial, intent changed, stop). Change: `sources` is relaunched with her words, then rules, facts, critic, then approve again.
  - G3.P, test plan (stop). Separate approval answer; the same stop answers apply (2a at_stop). Test roots the performer proposes are confirmed here (2e).
  - G5.P, bug or not (stop). Form `bug_or_not`: every draft shown whole; a failed manual case attaches `manual_pass_report`. Answer options sit in `questions.yaml` (C4-3), outside the zone.
  - G6.P, before MR and any outward write (stop, never waived). She sees the test report; the report's Product bugs come first. Her answer opens `publish` rows for the delivery launch. Each outward write needs a live permission row (X5).
  - Critical question: a question, not a stop. Her answer is stored verbatim with its executor (AR-24). It can also pass a debt, through `ask.py ask --form critical` (2c).
  - Dead end (`dead_end`, at `no_move`): `retry` (her words go to the performer, one relaunch past the threshold), `go_on_without` (only where the debt's rule allows a pass), `stop`. At the story cap: raise it by her number, or `stop`; no retry.
  - Free words at any question: not a tool-written option, so they go to the asking stage's performer, classed OPTION, FIXES, REOPEN, STOP or REMARK (2a). Free words never become allow, accept, a pass or a waiver.
  - Permissions (write, publish, branch switch, secret write) are asked through `ask.py` with a scope. An unknown root is asked once at first need (2e).
  - Non-blocking: a `notice` at the delivery return names blocked items; a `delivery_blocked` entry holds the stage `held` until she answers (2a). `collect` (C4-9) is a form for project scope. Onboarding asks at most ten questions (C4-12). `stops_waived` is a standing word in knowledge, not a question (C3-6).
  
  **4. REFUSALS, CUTS, DEAD ENDS**
  - Refusals name all debts at once, each with a door (2c). Examples: X5 refuses an outward write with no live permission row; an `outward_writes` add is refused (door: make the write under her permission); a `launches` add is refused (door: start the work through `run_stage.py`); `passes` and `permissions` are refused in comparison or night.
  - A refused stage is relaunched for its remaining debts. After `refusal_relaunch_max` (2) relaunches of the same set, the last carries a warning; the next refusal is `no_move`.
  - `no_move` also comes from: a second cut on the same set, a second test timeout on the same obligations, a second break (cuts and breaks share A1's count), a launch error, an unavailable model, explore's X3 or X5 debt left open, or the story cap reached. The written rows stay; the stage goes to `stopped` with a `dead_end` question.
  - Fix rounds spent: findings go to the report as `to_report`; work goes on.
  - Context over the window: rows are handed by reference, never cut, never a refused launch.
  - No factory binary, or launch unproven or stale: the agent-led path (C4-1), said once.
  - Comparison and night: no question at `no_move`; `stopped` with debts named in the report. No permission is asked. An unknown root or outward write is refused and named in the report; other work goes on. Night roots are only those already in knowledge; comparison roots are only the launch-time ones (2e). Passes are refused, and a stop is named in the report.
  - Waived stop (`stops_waived`): the approval move does not run; the document still reaches her, critic-seen; the report says "awaiting your word". G6.P is never waived.
  
  **5. STORY RECORD AND FILES**
  Story record `<work_root>/stories/<id>/record.yaml` (2a). Its one writer is `record.py` (`init`, `add`, `revise`, `stale`, `empty`, `check`). Section writers and readers:
  - sources, understanding, requirements, questions: stage 1 performer (questions also via `ask.py`). Readers: `context.py`, `exit_check.py`, `docs_build.py`.
  - expectations: stage 3 performer. Readers: `context.py`, `run_stage.py`, `exit_check.py`, `critic.py`.
  - cases: test case author at `tests`; the `reds` performer reworks them. Case text lives in files under `<story>/cases/`.
  - runs, evidence, tests: `run_tests.py` and `evidence.py`.
  - probes, critic_findings: `critic.py` only.
  - questions, passes, permissions: `ask.py` only. Permissions are read through `record.permitted`.
  - reds, bugs, findings: `reds` performer.
  - decisions: the asking stage's performer (free words); `run_stage.py` for `agent_path`.
  - factory_findings: the stage performer that received her words; read by the dashboard view `factory_problems`.
  - launches: `record.note_launch` only (from `run_stage.py`, `critic.py`); read by `record.launched`.
  - outward_writes: the `outward_write` hook only, through `note_write`.
  - delivery: stage performers and the delivering performer; read by D1, X5, G6.1.
  - Writer not stated in the zone: exits, shortfalls, links, results.
  Other stores:
  - `<work_root>/stories/<id>/docs/` (default `docs_place`) and `evidence/` (default `evidence_place`): documents written by each stage performer (C3-5); read by her at stops and by the critic.
  - `runs/journal.jsonl`: one writer `journal.py`; read by `dashboard.py` only; no gate reads it (2f).
  - `.light-factory/knowledge.yaml` under the project root: one writer `knowledge.py`; `context.py` delivers entries whole, with links.
  - Test code: where the project keeps its tests; the performer proposes the place and she confirms it as a `repositories` root (2e).
  - Factory repository (§1 layout): `factory/` (craft, data, templates, tools, hooks, skills, tests); `forge/` (rules, budgets, specs, tools, tests, hooks); `measure/`; `logs/journal/` (forge journal, written by `forge/tools/journal.py`); `CLAUDE.md`; `.claude/`; `.github/workflows/ci.yml`.
  
  **6. NUMBERS**
  - `refusal_relaunch_max` = 2 (2a stage states). The zone names the key, not its file; §1 says loop thresholds stay data rows.
  - One relaunch past the threshold for `retry`; free words relaunched once (2a).
  - Second cut, second timeout, second break: `no_move` (2a, A1 count).
  - Story cap: its value is in A1, outside the zone.
  - `questions_max`: optional on a stage row (`factory/data/stages.yaml`); absent means no cap.
  - `parallel_max` default, `test_timeout_s` default, `marathon_minutes`: keys in C3-6; values not in the zone.
  - Onboarding: at most ten questions (C4-12; `onboarding-topics.yaml`).
  - Fix-round count: not in the zone (F8 cited).
  - Documents: no line, row or byte limit (2d). Content is never refused for size (2a).
  
  **7. CLASHES**
  - §6 seams row: "8: same launcher, `mode: night`" lists night as a future phase, but the 2a header already defines `mode` as `live|comparison|night`, set at init.
  - §6 seams row: "6: configurable routes and agent-led work" lists the agent-led path as future, but route `none` and C4-1 already define it (2b).
  - §5 traceability row 1.9: "other routes: phase 6". Phase 6 has no card, only the §6 seam row.
  - 2a no_move: "explore's X3 or X5 debt". No stage named `explore` is defined in the zone.
  - Frame header: "Amended by cards A, B (parts 4, 4b)", and many pointers to A1-A37, W-, D-, F-, S-, P-, R12. These are not in the zone; not checked.
  - 2a at_stop: "C4-3 DISAGREEMENT". A label inside C4-3, not in the zone.
  - `forge/tools/journal.py` (C1-4) and `factory/tools/journal.py` (2f) share a name with two owners. Not a contradiction.
  - Pointers outside the zone: `factory/RULES.md` (§1, 2d), `docs/TESTING.md` (§6), A27/PL12 (§6).
  - Searched and not found: "conductor", "night-mode card", "waits for the night-mode card". The plan file is cited only as a pointer, not as a live document. None seen.
  
  Trail: Read of the brief; Grep (pattern ".", count) on the spec; Read of the spec at offsets 0/150/298/330; Grep (-i) `conductor|night-mode card|waits for|phase 6|phases 11|explore|RULES\.md|DISAGREEMENT|journal\.py|refusal_relaunch_max|Amended by cards` on the spec, which returned matches for "journal.py", "phase 6", "explore", "DISAGREEMENT", "Amended by cards", so the search is positive; Grep "waits for|phase 6|explore" with context.
  
  Not done: Parts 2, 2b, 3, 3b, the plan, the reviews, the A and B amending cards, `stages.yaml`, `routes.yaml`, `questions.yaml`, `gate-rules.yaml` and `factory/RULES.md` are outside the zone and were not read. The main checkout was not read, per the brief. No design judgment given. The brief asks for about 1500 words, while CLAUDE.md caps a final message at 2,000 characters; I followed the brief's length, so the report is not truncated.


## t-9964HOU -- parts 2, 2b

  ZONE REPORT: part 2 and part 2b, cards C0-2..C0-5, C1-7..C1-9, C2-1..C2-8. Clone at /tmp/claude-0/s/375135407914/scratchpad/l151-clone. Both files read whole.
  Length note: the brief asks about 1500 words; CLAUDE.md caps a final message at 2,000 characters. I followed the brief. The Lead should decide which wins.
  
  1. CARDS (file::card)
  - C0-2 | Freezes the MyBooks test material as a measuring copy, with a truth table, before any page | data: `measure/mybooks/` (`truth.yaml`, `project.yaml`); no code.
  - C0-3 | Same freeze for the ao3-wrapper test project, with `confirmed` flags per card | data: `measure/ao3-wrapper/` (`truth.yaml`, truth/1).
  - C0-4 | One launcher and one scorer for measuring runs | tool: `measure/tools/arm.py` (prepare, launch, answer, collect); `measure/tools/score.py` (cells, passes, compare); test `forge/tests/test_score.py`. Rule: every launch is `mode: comparison`.
  - C0-5 | Two free-agent baseline runs per project, each judged by a fresh critic | measuring run: `measure/runs/baseline/`.
  - C1-7 | Carry list of the old weekly checks; empty sibling-axis table | markdown: `forge/calibration.md`, `forge/siblings.md`; key script.
  - C1-8 | Factory binaries for six targets, a `version` line, a host build, a release check | tool: `forge/tools/factory_build.py` (build, host, check); `factory/cmd/factory/version.go`; CI row `factory-build`; `.github/workflows/release.yml`.
  - C1-9 | Go quality rows, suppression ratchet, vulture | tool: `forge/tools/go_checks.py` (fmt, vet, test, mod, dead, crap), `forge/tools/suppress_ratchet.py`, `forge/tools/vulture_ratchet.py`; CI rows.
  - C2-1 | Form of a craft page, its index and its checker | data: `factory/data/craft-pages.yaml`; tool: `factory/tools/pages_check.py` (`--write-how-checked`); page form `## Outcome`, `## Craft`, `## How checked` (generated), `## Examples`, `## Seeded tasks`.
  - C2-2 to C2-5 | 13 craft pages | page: `factory/craft/requirements.md`, `questions.md`, `report.md` (C2-2); `check-selection.md`, `levels.md`, `automate.md`, `regression.md` (C2-3); `test-code.md`, `manual-pass.md`, `exploration.md`, `stand.md` (C2-4); `red-analysis.md`, `bug.md` (C2-5). Rule text also in C2-2 (questions, ten rules) and C2-3 (automate, missing test base).
  - C2-6 | Seeded-defect sets with a key, and a runner | data: `measure/seeded/<page>/<task>/` (`task.md`, `input/`, `key.yaml`); tool: `seeded.py` run and score; test `forge/tests/test_seeded.py`.
  - C2-7 | Measuring run: free agent with pages vs without | measuring run: `measure/runs/craft-pages/` (`result.md`).
  - C2-8 | Measuring run by hand: cost of the six-stage chain | measuring run: `measure/runs/stage-chain-spike.md`; `measure/autonomy/` (key, fixture, answers). No code.
  
  Which pages exist: none in the clone. `factory/craft/` is absent (Glob). The 13 pages are named by C2-2..C2-5 only.
  Stage and role per page: the index `stages` field is empty until C3-2 (C2-1), and the stage table is not in my zone. Zone hints only: `stand` is "stage 2" (C2-4, F22 (a)); `check-selection`, `levels`, `automate` belong to the plan step (C2-3, G3.P); `test-code` to the tests step (C2-3, C2-4); `red-analysis` to `reds` (C2-4 edges); `bug` to G5.3 (C2-5).
  How a critic uses them: C2-1 gives each page a generated `## How checked` with the due gate rows, the common critic criteria (`common` entry, F212) and the page's `critic_criteria`. `context.py` hands pages whole to each stage. C2-4: the probe rule in `test-code` is read by the critic's probe at G4.C. C2-5: a bug fix is judged at G6.C. C2-8: critic contexts at G3, G4, G6. C2-6, C2-7: fresh critics judge runs against a key.
  
  2. FLOW (zone order)
  - Phase 0: freeze C0-2 and C0-3 (owner confirms disputed ao3 cards first, C0-3 K4), then C0-4, then C0-5.
  - Phases 1 and 2 run in parallel. No page is written before the C0-2 and C0-3 freezes (part 2 section 1).
  - Story chain (C2-8 names G1-G6): each stage is a fresh context started by `arm.py launch --task`, given its outcome, gate rows, accepted pages and the record. Critics at G3, G4, G6. The launch row is written before each launch.
  - G3.P is the plan approval (C2-3). G4.C is the probe (C2-4). G6.P is the outward batch (C2-5).
  - Binaries (C1-8): the Lead merges main into `release`, force-adds the artifact, tags `v<n>`. CI then judges it. A person runs `factory install --project <folder>` and gets one line, `follow <path>/START.md`.
  
  3. THE PERSON
  - C0-3 K4: owner confirms disputed ao3 cards, verbatim. No freeze without it. Stop not named (measurement step).
  - C2-2 `questions`: she hears about a material suspected discrepancy that checks cannot settle. Independent work continues. Non-blocking.
  - C2-2 rules (L-14 topic): one sentence per question; one question per kind; no ids, exit codes or stack traces; each option has a price line from a closed list; free answers are classed OPTION, FIXES, REOPEN, STOP or REMARK, never a permission.
  - C2-2 K3: owner reads the pages. Stop not named.
  - C2-3 check-selection: asks whether to return the missing behaviour, test the agreed subset, or accept a clarified scope. One `critical` question, or shown at the nearest stop (W-216).
  - C2-3 automate: the G3.P approval is the one ask. It writes the tests root. A direct `tests` entry gets one `critical` question at the first test write. Stop: G3.P is the plan approval; the text does not give it one of the five stop labels.
  - C2-3 levels: a missing level gets one adoption question with its reason (C3-6). Stop not named.
  - C2-1 live mode: the rule passes by her word through `ask.py ask --form critical --cause <id>`, with a `factory_refusal` option. Stop: critical question.
  - C2-4 stand: an unresolved consequential observation is asked under C2-2 (non-blocking).
  - C2-5 bug: origin choice (introduced / was there before / already registered / cannot be established). Stop: bug or not. The fix change is an outward write only under her permission (G6.P), or an `opens: story` row on the agent-led path.
  - C1-8: a system with no binary gets one question (A19). An unsigned-binary block returns the decision to the owner.
  - Measuring runs: the operator answers, and the operator is the launching model, not her (C0-4, C2-8).
  
  4. REFUSALS, CUTS, DEAD ENDS
  - `pages_check.py` (C2-1): red on an id in two pages (exit 1, both named), page/row mismatch, How checked not equal to regeneration, `amend:` outside A1-A35 and A37, a page missing the common lines. Missing section is a warning, exit 0. Door: `--write-how-checked` is the only road.
  - How checked line form (C2-1): `<id> (<when>; <predicate>): <debt> -- doors: <door>`. "A door naming critic.py is not your move."
  - `arm.py prepare` (C0-4): dirty source refused (P8), door "commit your settings file or move it out". No probe or no PROVED launch refused, door to START.md. Factory arm before `record.py` exists refused.
  - `arm.py answer` (C0-4): an unscripted question stays open. It never passes a gate or grants outward permission.
  - `score.py` (C0-4): broken YAML, unknown verdict, unjudged card refused, never a miss. `unsure` is counted apart. A `passes` row in a comparison record unscores the run.
  - `factory_build.py` (C1-8): `host` with no Go exits 2 "cannot build here". `check` off a release with a tracked binary is red, door `git rm -r --cached factory/bin/`. At a release, one byte off is red, door "rebuild by the release job". Missing Go exits 2, never green.
  - `go_checks.py` (C1-9): missing Go exits 2. `mod` refuses require, replace, exclude, go.sum. `dead` refuses an unreachable function. Suppress: a `//nolint` in `factory/` is red unless `--record W-<n>`.
  - `seeded.py` (C2-6): `--repeat` below 2 refused. `score` refuses a folder without `finished.txt`. A key in the agent's context voids the run. `arm.py` absent gives `unmeasured`, never a direct call.
  - Cuts and caps: a context over the host window gives rows by reference and an `over window` journal line (C2-8, W-353). Fix rounds and relaunches are not walked in the spike; the ratio is a floor.
  - Dead ends: C2-8 outcome `over` (ratio above 2) or `incomplete` sends a finding to the Lead; phase 3 waits. C2-7: a page worse on any row goes back. An order-dependent winner after one rejudge is `unmeasured`; no third judgment.
  - Modes: `mode: comparison` on every measuring launch; `passes` refused there (C0-4, C2-8). Live mode: the person's word passes rules (C2-1). "Unattended mode" appears once: the question goes to the report (C2-2). Night mode: not named in my zone.
  
  5. STORY RECORD AND FILES
  - `record.yaml` (part 1 2a shape): C3-1 `record.py init` sets `mode: comparison`; `record.note_launch` writes `launches` rows. C2-8 hand-writes a stub. Read by `score.py` (`passes`) and `arm.py` (refusal if absent).
  - `permissions` row, `outward_permission` entry (C2-3): written on her `allow` (C3-1). Read by the G3.P message.
  - `findings` entry `about: plan:where_tests`, `kind: tests_root` (C2-3): written by the plan step; read at G3.P.
  - Journal lines: `over window` (C2-8, C3-2); `no_move` with `cause: host_launch` (C0-4, C4-13).
  - Project knowledge (named, writer not stated): `test_base` (C2-3), `commands.test` `found:<root manifest>` (written by the tests step, C2-3), `applies: reds` (C2-5), `parallel_max` (C2-4), `understanding.goal` (C2-1), `chat_language` (C2-2), the stand `variants` key (C2-6).
  - Factory repo: `factory/data/craft-pages.yaml` (C2-1; read by `pages_check.py`, `context.py`); `factory/craft/*.md` (C2-2..C2-5; read by `context.py`, critics); `gate-rules.yaml` and `stages.yaml` (C3-3; read by `pages_check.py`); `red-causes.yaml` (C3-3; read by `red-analysis`); `record-schema.yaml` (C3-1; level list read by `levels`); `factory/RULES.md` Delivery and reporting (default bug form, read by `bug`); `forge/budgets.json` `crap_limit` (C1-9); `forge/factory-build.json` (C1-8).
  - Measurement: `measure/seeded/` (written before any run; read only by `seeded.py`); `measure/runs/baseline/`, `craft-pages/`, `autonomy/`, `stage-chain-spike.md`; `answers/` (operator answers per run).
  
  6. NUMBERS (carrier in brackets)
  - 13 pages (C2-2..C2-5; my count).
  - 65 ids, each in one page or `not_carried` (C2-1 K1 [craft-pages.yaml]). My count of the statement map: 73 ids minus 8 `not carried` = 65.
  - `seeded.py run --repeat N`: default 2, floor 2 (C2-6 [CLI, code constant]).
  - At least 2 fresh runs per arm (C2-8 K5). Four `free+pages` runs, two per project (C2-7 K1). Two control pairs (C2-7).
  - Ratio threshold 2 (C2-8 K3 [spike outcome line]).
  - `truth.yaml`: 24 cards per version (C0-2 K2 [truth.yaml]).
  - 52 old weekly checks (C1-7 K1 [forge rules, fp section B]).
  - `crap_limit` 20 (C1-9 K3 [forge/budgets.json]). vulture `--min-confidence 60` (C1-9 (3)).
  - Six Go targets (C1-8 [forge/factory-build.json `targets`]).
  - 99 `# noqa` sites in 32 files at HEAD (C1-9 (2) [grep, stated in card]).
  - About 18.6-19.2 MB per release (C1-8 edges; estimate, not verified).
  - Seeded sets: a parametrised test in four variants; a fixture with three planted bug roots; a message shown three seconds (C2-6).
  
  7. CLASHES
  - Money (C2-7, C2-8, C0-4, part 2 section 1): part 2 says "no money figure in any file (F7)". C2-8 writes "price per context and in total with tariff date" into `measure/runs/stage-chain-spike.md`. C2-7 writes "price per run" into `result.md`. C0-4 says "Keys matching cost|usd|price are dropped before any repo write". C2-6 takes "price from the arm's run row" into score rows.
  - Plan and recon paths (part2, part2b headers): "plan = `forge/specs/20261125-forge2-light-factory-plan.md`". The clone has the plan and recon files only under `forge/archive/`. The C2-1 statement map cites `...-recon-references.md` and `...-recon-role-slices.md`; the same archive holds them.
  - `amend:` range (C2-1 K5): "outside A1-A35 and A37". An amendment card A36 exists (`forge/specs/20261125-forge2-light-factory-spec-part4-3.md`, "A36 The explore launch"). No amended-by line in my zone names A36. The range may be a gap.
  - C2-6 names "measure/runs/forge-roles/critic/20261126 and 20261126-2" as committed. Neither exists under that path in this clone.
  - Stale-text search: "conductor", "night-mode card", "plan file as a live document": none seen (positive control hit "waits for the" in the same file). Card pointers to C3-1..C3-8 and C4-1..C4-15 resolve to bodies in part 3 and 3b; C0-1 and C1-1..C1-6 resolve to frame table rows.
  
  Trail
  - Read: `measure/…` no; read brief `/tmp/claude-0/s/375135407914/scratchpad/desc/brief.md`; read `forge/specs/20261125-forge2-light-factory-spec-part2.md` (whole) and `…-part2b.md` (whole); read `…-part4-3.md` (A36 header check).
  - Grep: `^#` headers in both files; `(?i)night|unattended|conductor|waits for the|plan file|mode: live|mode: comparison` (both files; control hit); `(?i)price|money|cost|usd` (both files); `^#{2,4} (C[0-4]-\d+|A\d+|D-\d+|G\d)` over `forge/specs`; `gate-rules…|red-causes…|record-schema…|stages…|craft-pages…|pages_check|seeded.py|arm.py launch|note_launch|context.py` in part3; `A36` in part4-3; `C0-1|C1-6|C1-3` in the frame spec; `conductor|night.mode|plan file|live document` in part2b.
  - Glob: `forge/specs/**/*`; `**/*{references,role-slices,light-factory-plan,forge2-light-factory-plan}*.md` (archive hits); `measure/**/*`; `factory/{craft,data,tools}/**/*`; `measure/runs/forge-roles/critic/*` (empty); `**/*recon*` (empty).
  
  Not done
  - Other zones (part 1, part 3, part 3b, part 4, part 10) were read only for pointer targets. Their bodies were not summarised.
  - The C3-2 stage table was not read, so the page-to-stage map is given only as the zone's hints.
  - The archived plan and recon files were not opened; I checked only that they exist under `forge/archive/`.
  - `experiments/` is not in the clone; the truth-table hashes and `factory/data/` contents beyond `secret-patterns.yaml` were not checked.
  - No claim here is a live-state claim; everything is what the spec text says.


## t-9965HOU -- part 3

  Zone: /tmp/claude-0/s/375135407914/scratchpad/l151-clone/forge/specs/20261125-forge2-light-factory-spec-part3.md (sections 1, 2 with cards C3-1..C3-8, and 4). Read whole in chunks. Cards C4-x (part3b), frame 2a-2g and A-cards are outside this zone and are cited only as pointers.
  
  **1. CARDS**
  
  - C3-1 | The story record: one YAML file per story, with typed sections and checks on every write. | built as: data `factory/data/record-schema.yaml` (plus `empty-outcomes.yaml`, `factory-problem-kinds.yaml`); tool `factory/tools/record.py` (`init`, `add`, `revise`, `stale`, `empty`, `check`; library `load`, `permitted`, `note_write`, `note_launch`, `launched`, `group_checks`, `stage_groups`, `close_stop`); test `factory/tests/test_record.py`. No page, no hook.
  - C3-2 | The six stage rows and the onboarding row, the two route rows, the data loader and the W1 walk, and the context file each performer reads. | data `stages.yaml`, `routes.yaml`; tool `factory/tools/rows.py` (`load`, `walk`), `factory/tools/context.py`; test `test_rows.py`.
  - C3-3 | Gate rules: which rule falls due at which stage, its door, the reasons and red-cause lists, and the exit check. | data `gate-rules.yaml`, `reasons.yaml`, `red-causes.yaml`; tool `factory/tools/exit_check.py` (`--when exit|after_critic`, `--doc-presence`); test `test_exit_check.py`.
  - C3-4 | World diff: which files a group's agent changed. | tool `factory/tools/world.py` (`snapshot`, `diff`, `touched`, `note`, `hunks`); test `test_world.py`. The `observe` hook calls `world.py note` (C4-5).
  - C3-5 | Person documents: understanding, test plan, manual pass report, test report, bug body, cases, bugs. Each has a default form and a rule for when it is owed. | data `person-docs.yaml`; tool `factory/tools/docs_build.py` (`facts` only); test `test_docs_build.py`. Default forms are craft-page examples (C2-x), not code.
  - C3-6 | Project knowledge: keys that tools read, and free entries. | data `knowledge-keys.yaml`; tool `factory/tools/knowledge.py` (`get`, `set`, `add`, `list`, `applicable`); test `test_knowledge.py`.
  - C3-7 | Delivery targets: one default target `md`, plus per-item delivery rows with a receipt or state. | data `delivery-targets.yaml`; the performer writes rows through `record.py`; test `test_rows.py`.
  - C3-8 | Expectation source kinds. | data `expectation-sources.yaml`; read by `record.py` and `exit_check.py`.
  
  **2. FLOW (as this zone tells it)**
  
  Route `story`: sources, product, plan, tests, reds, report. Route `onboarding`: onboard (C4-12 is outside this zone).
  
  For each stage: a performer (an agent) writes its sections through `record.py add`. At exit, `exit_check.py` lists debts. The performer closes each debt by its door, or returns. The launcher relaunches with the debts (C3-3). Stages plan, tests and report also have a critic (C3-2). Then the `after_critic` rules run, such as D1 and G6.1 (C3-3). Then the stop: the person answers (C3-2, C3-5). `close_stop` (called by `run_stage.py`) sets the stop's answer and the stage's `exited` state (C3-1).
  
  Tests stage (C3-2): two performers per group. The case author writes `cases`. The automator writes tests. Groups come from `check_group` labels; `parallel_max` is 2. Each performer's context lists its group's checks (C3-2, C3-1 `group_checks`).
  
  After the report stop: a delivery launch writes results to destinations. The `outward_write` hook asks `permitted` for each outward path (C3-1, C3-3 X5). The facts file is rewritten after any X5 debt (C3-5).
  
  **3. THE PERSON**
  
  - Sources stop (G1.P): she sees `sources_check`, then the understanding document. One stop, `approve` (C3-2, C3-5).
  - Plan stop (G3.P): she sees the test plan and answers `approve`. Approving the plan writes the test roots into `repositories` (C3-6, `sets_keys`).
  - Bug stop (G5.P): she sees bug drafts with options and cost. With no drafts the stop is not asked (C3-5; gap note in section 4).
  - Report stop (G6.P): she sees the test report and answers `approve`. It is never waived (C3-2, C3-6).
  - Product stop: a `critical` question only. It is never waived (C3-2).
  - After G6.P: one question `outward_unpermitted` if an X5 debt was found at the delivery launch. One `notice` names the delivery states (C3-7, C3-5).
  - Questions by `ask.py` (C3-6, C3-3): `critical` forms; `--about knowledge:<key>` for places outside the granted roots, for person-only keys, and for `who_answers`; one question for a scope that is unclear; one adoption question when a level is missing; one question per point for a found practice that contradicts testing logic; one question for an `on_unknown: ask` gate; `said_in` for a "person decided not to check" reason.
  - Shown but not asked: facts sections "Open questions", "Awaiting your word", "Goes outward" with `unpermitted` marks, and late requirements listed as unconfirmed (C3-5).
  - What answers do (as the zone states them): `approve` closes the stop; a fix answer starts a fix round; `partial` and `fixes` change the "changes since shown" list (C3-5); a waiver answer skips a stop, but only from an explicit option, never from free words (C3-6). Option names and the full answer list are in C4-3, outside this zone.
  - Comparison and night: no person answers. The launching model answers, and its answer is no person's word (C3-2, C3-6).
  
  **4. REFUSALS, CUTS, DEAD ENDS**
  
  - `record.py`: a batch with any bad row writes nothing, and every bad row is named. Refused: unknown section or field, enum out of set, dangling reference, mode-barred rows (`passes`, `permissions` in comparison or night, door "stop named in the report"). A performer's `add` of `passes`, `probes`, `permissions`, `launches` or `outward_writes` is refused with a door. Busy lock: "record busy", retry. Unreadable record: exit 2, never read as empty (C3-1).
  - `knowledge.py`: `set` without `--source` refused. Person-only keys refused from `found:`. A free-word `stops_waived` refused. Non-UTF-8 refused. An empty value refused. A place outside the roots refused, door "ask the person" (C3-6).
  - `exit_check.py`: 0 met; 1 debts, each with its doors; 2 unreadable; 3 unknown only, with a default (C3-3).
  - `context.py`: never refused. Over the window, rows go by reference and exit 0 (C3-2).
  - `world.py note`: busy past the wait, a gap mark is created and exit 3. X3 then reads "unknown", never an empty compare (C3-4).
  - Delivery: a case whose file changed after its row is refused before upload. An unknown outward send is re-checked before retry (C3-7).
  - Dead end: a role that cannot work says so by a `critical` question or a named reason (C3-2). At a dead end nothing is asked, and the stage is marked `stopped` (C3-3, C4-1 by reference).
  - Caps: no document or form has a line or byte limit (C3-5). Field text is never cut (C3-1).
  - Comparison: `passes` and `permissions` refused; no outward target; `md` under the clone only; launch-time keys read, never written. Night: no clone; keys from project knowledge only; no permission asked; no outward target (C3-7).
  
  **5. STORY RECORD AND FILES**
  
  Story record: `<work_root>/stories/<id>/record.yaml` (the path is in frame 2a; this zone uses `record.yaml`, its lock `record.yaml.lock`, and `<story>/...` folders). Only `record.py` writes it (code, C3-1).
  
  - Header: written by `init`. The `stages` entries (`state`, `since`, `stop_closed`, `stop_answer`) are set only by `close_stop`, which `run_stage.py` calls (code).
  - Written by a stage performer through `record.py add --by`: `sources`, `understanding`, `requirements`, `questions`, `runs`, `evidence`, `knowledge_writes`, `expectations`, `checks`, `diff_hunks`, `cases` (case author at tests; the reds performer after G4.C), `tests`, `links`, `results`, `reds`, `bugs`, `findings`, `assumptions`, `delivery`, `unknowns`. The stage rows in C3-2 name these. This zone gives field rules for some; the rest are in frame 2a. Who writes `exits` is not stated in this zone.
  - Written by code only: `passes` (`ask.py`), `permissions` (`ask.py`, from an allow answer), `probes` and critic `reason_verdicts` and `critic_findings` (`critic.py`), `outward_writes` (`note_write`, from the outward-write hook), `launches` (`note_launch`, from `run_stage.py` and `critic.py`), `factory_findings` (C4-9 collector and listed writers). Answer rows are written by `ask.py` with speaker `person`. Evidence fields by `evidence.py`; run fields by `run_tests.py record`; `sha256` by `record.py`.
  - Readers: `record.load` (every tool); `context.py`, `exit_check.py`, `docs_build.py facts`, `dashboard.py`, `critic.py`, `run_stage.py`, and `permitted` (X5).
  - Derived files (not the record): `<story>/facts/<id>.yaml` (`docs_build.py`), `<story>/runs/context-*.md` (`context.py`), `<story>/runs/world-*.yaml` and `observe-*.jsonl` (`world.py`), `<story>/docs/`, `<story>/evidence/`, `<story>/delivery/md/`, `<story>/unrecorded/`. The journal is never read by gates (D-41).
  
  Project knowledge: keys in `factory/data/knowledge-keys.yaml` (one row per key a tool reads). Values and entries in `knowledge.yaml`, with an append-only history, written by `knowledge.py set` and `add` under lock (C3-6). The path is in frame 2g (`.light-factory/knowledge.yaml`); this zone gives only the name and `work_root`. Project-scope answers sit under `<work_root>/project-answers/` (C4-3, C3-6 deps).
  - Entries have `text`, `link`, `source`, `applies`, `scope`, and a rank (`person` or `found`).
  - Read by `context.py`, which prints `knowledge.py applicable` in a fenced block, and by performers through `get` and `list`.
  - Asked only through `ask.py`, with `--about knowledge:<key>`. Person-only keys take only her answer.
  - Precedence: answer, then found practice, then factory default (C3-6).
  
  **6. NUMBERS (value; carrier)**
  
  - `record_lock_wait_s` = 10 (zone says "data, 10"; no row in C3-6's key table; the zone names no file for it. It appears in part8 of the specs, outside this zone).
  - Lock poll every 0.2 s; a stale lock (dead pid) breaks after 60 s (C3-1, literal text).
  - `parallel_max` = 2 for tests (`stages.yaml` row; key `parallel_max`, C3-6).
  - `questions_max` = 10 for onboard (`stages.yaml`).
  - `test_timeout_s` = 1800 (key row, C3-6). `build_identity_timeout_s` = 30 (key `stand`). `marathon_minutes` = 20 (key row, read by `dashboard.py`).
  - `start_load_bytes`, `context_window_bytes`: named in C3-2; the window's value is in C4-5, outside this zone.
  - Stop ids: 4 (G1.P, G3.P, G5.P, G6.P). Levels: 6 rungs (`record-schema`). Red-cause kinds: 10 (`red-causes.yaml`). Expectation kinds: 6 plus `none` (C3-8). Mock answer sources: 6 (C3-8). Delivery states: 5 (C3-1). Knowledge outcomes: 4 (C3-1). Factory-problem kinds: 9 (C3-1).
  
  **7. CLASHES**
  
  - Header pointer: "plan = `forge/specs/20261125-forge2-light-factory-plan.md`". No file exists at that path in the clone. The copy is at `forge/archive/20261125-forge2-light-factory-plan.md`. Zone cites "plan 1а rule 1" (C3-1 edges) and "plan v1.10 F1" (C3-2 test) as rule sources.
  - Gate table (C3-3) has no row for G3.5, G4.6, G5.4, G6.4 or D4. The stage rows name them ("G3.1-G3.5 / D1" in C3-2 `plan`; "G4.1-G4.4, G4.6" in C3-2 `tests`). C3-3 K1 says each frame-3 id has one row.
  - Section 4, gap notes: "2a conductor out with no section -> F43" and N5's "conductor target state". The conductor is no longer in the zone's text. Only these historic notes remain.
  - Section 4: "`empty: no_bugs` closes G5.P". The zone names only `no_cases` and `no_autotests_planned` as empty-outcome kinds (C3-1). `no_bugs` has no row here.
  - Pointer: "Bodies C4-1..C4-8: part 3b". Part3b also holds C4-9 to C4-15, which this zone cites. Partial pointer, not broken.
  - C3-3 X5 row: "for a `delivery` row with an attempt none". Ambiguous wording.
  - Negative claim checked: "waits for the night-mode card" is not in the zone. Positive control, same pattern: the word "night" matches 12 times, and "conductor" matches 2 times.
  
  **Not done**
  
  - Did not read part3b, the frame or the A-cards except to confirm the cited ids have headings.
  - Did not establish who writes `exits` rows; the zone does not say.
  - Did not verify `record_lock_wait_s` in its carrier file.
  - Did not check the live repository. The clone is at 7425eb3, as the brief says.
  - The brief asks for about 1500 words. CLAUDE.md Worker duties caps a final message at 2,000 characters. I followed the brief's length and flag the conflict for the Lead.
  
  Trail: read the brief; read the zone file in chunks; Grep headings `^### C[0-9]-[0-9]+`, `^## `; Grep `conductor|waits for the night|night-mode card|plan file|part3b|C0-4|C4-1[0-9]`; Grep `G3\.5|G4\.6|G5\.4|G6\.4|\bD4\b`; Grep `night` (case-insensitive); Grep the number pattern `_max|_s|_bytes|minutes`; Grep `record_lock_wait_s` in `forge/specs`; Grep `^#{2,4} A[0-9]+` in `forge/specs`; Grep `no_bugs`, `no_cases`, `no_autotests_planned`, `empty-outcomes`; Glob `forge/specs/2026112*-forge2-light-factory-plan*.md` (no results); Grep frame headings `2[a-g]` in the frame spec.


## t-9966HOU -- part 3b, C4-1..C4-5

  ZONE REPORT: part3b, cards C4-1 to C4-5 (whole zone read in chunks). File: /tmp/claude-0/s/375135407914/scratchpad/l151-clone/forge/specs/20261125-forge2-light-factory-spec-part3b.md
  
  ## 1. CARDS
  - C4-1 | The launcher: starts a stage or group, works out each state, makes one move, records each launch. | built as: tool `run_stage.py` (`start`, `next`, `resume`); data `routes.yaml`, `stages.yaml`; rule text (the state table).
  - C4-2 | The critic: a fresh reader at gates G3, G4, G6; judges the work, probes tests on broken copies, writes findings. | tool `critic.py`; page: the stage's critic page; rule text.
  - C4-3 | Stops, question forms, and the only writer of answers, passes and permissions. | tool `ask.py`; data `questions.yaml`; templates `templates/<lang>/`; rule text.
  - C4-4 | Runs tests, keeps raw output, records runs made outside the tool, keeps captures. | tool `run_tests.py` (`run`, `record`), `evidence.py` (`capture`); data `runner-forms.yaml` (help only).
  - C4-5 | Hooks: block outward writes and secrets, log touched paths; the first host profile. | hooks `factory/hooks/outward_write.py`, `secrets.py`, `observe.py`; tool `host_adapter.py`; data `hook-points.yaml`, `factory/data/hosts/`.
  
  ## 2. FLOW
  Launch (C4-1):
  1. `run_stage.py next --story <id>` reads record and journal, computes each stage and group state, takes one move. After a stop: `resume --story`.
  2. For a launch: `context.py` builds the context, `world.py snapshot` runs, then `record.note_launch` writes the `launches` row before anything starts. Record busy: nothing starts, printed `launch deferred: record busy`. Then `host_adapter.launch_line` starts the agent with `FACTORY_*` env.
  3. The performer writes rows through `record.py` and returns by asking for exit.
  
  Exit gate (C4-1, states `open`, `in_critic`, `refused`):
  4. `exit_check --when exit`. Met: `docs_build.py facts` if a document is due, then `in_critic`. A due document not written, or any debt: `refused`. Unknowns (exit 3): a `default` unknown goes on and is printed; an `ask` unknown holds its rows until answered.
  5. Critic (C4-2): open findings -> `fix_round` (relaunch with the findings). Limit `fix_rounds_max` (2); when spent the findings go to the report (`to_report`). No open findings -> `after_critic`.
  6. `after_critic`: a G4.5 gap -> the critic runs the unprobed tests and agent-command runs, with no counted re-run. Any other unmet rule -> `refused`, relaunch, back to `after_critic`.
  7. `at_stop`: `ask.py` sends the document and every due question in one message. Her answer: approved -> `exited`; fixes -> `fix_round` with her words; partial -> returned rows staled, `open`; intent changed -> `approved_plan_seq` null, earlier stage reopened; stop -> `stopped`; free words -> the stage's performer classes them (section 3).
  
  Refusal and relaunch (C4-1 `refused`): a refusal is an exit check with debts. The journal records stage, group, rule, rows. The relaunch block carries each debt's `what` and doors verbatim, her answers with their question ids, every live unknown `delivery` row with the re-check line, and "relaunch n of refusal_relaunch_max"; never a transcript. A pass is her answer that lifts one named debt (only `ask.py` writes `passes`; bound to the stage, group and rows; never over D1). A third identical refusal -> `no_move`. An X5 debt on a `delivery` row is never relaunched (C4-1, C4-3).
  
  Cut (C4-1, C4-2, C4-4): a launch stopped by the host or a cap; state `cut`. Its ladder is A1, which is outside this zone. Here: a launch that ends with no cut event and no return is resumed as after a cut; the resume check of `stopped` runs first; a delivery relaunch re-checks every unknown row before any retry; a second break of the same work reaches the dead end; a cut test run keeps its output with status `cut`; a cut critic launch restores probed files from byte copies before any move.
  
  Dead end (C4-1 `no_move`, THE DEAD END): reached by: still refused after the last relaunch; a state the data lacks; a launch error; a second cut on the same set; a second test timeout on the same obligations; a model not available; explore's X3 or X5 debt left open. Live mode: `run_stage.py` moves to `stopped` and asks one `dead_end` question. Code fills the text: stage, group, each debt by plain name with its refusal text, what was tried. Options: `retry` (her words ride it; one relaunch past the threshold), `go_on_without` (only where the rule allows a pass), `stop`. After cuts, the question also names `knowledge:caps`; a number in her answer sets that cap. At the story cap only two options: her number, or stop.
  
  ## 3. THE PERSON
  Stops, as the brief names them:
  - Sources and understanding (G1.P): `sources_check` (class `requirement_intent`): `agree` (goes on to `approve`), `change` (sources relaunched with her words), `stop`. Then `approve` for the understanding.
  - Test plan (G3.P): `approve`: approved / fixes / partial / intent changed / stop. Option "approve, and do not stop here again" writes a waiver for that stop only.
  - Bug or not (G5.P): `bug_or_not`, one section per draft. Options include filing, not needed, and `prove_by_run` (for a draft resting on a source quote only, sent back to `reds`).
  - Before an outward write (G6.P): `approve` reads "approve" only when the verdict is yes and the gap lists are empty; else "approve as is: deliver with the known gaps". Her remarks print before the options. The same batch carries one `outward_permission` per destination (`allow` / `go_on_without`) unless a live `publish` row covers it. G6.P is never waived. After it: `delivery_blocked` per refused item (`retry` / `go_on_without` / `stop`); `outward_unpermitted` per write made without permission (`accept` / `leave_open`).
  - Critical question (critical question stop): she sees why it blocks and what was tried. Options: the role's options, plus `go_on_without` for product, person or environment causes. `env_missing` offers `factory_does` (only with an exact change and undo), `person_does`, `person_runs`, `go_on_without`, `accept_always`.
  - `new_requirements` (A3): `is_requirement` / `not_requirement` / `decide_later`, asked at the performer's exit. C4-3 gives no class for it.
  - Non-blocking: `notice` (no options, one fact, e.g. delivery states after G6.P); `collect` (her words stored); a build confirmation, only at a due stop.
  - `approve` and `dead_end` have class `stop_word`. `dead_end` is not one of the five named stops.
  - Free words (C4-1, C4-3): never allow, accept, pass or waiver. The asking stage's performer classes them as OPTION / FIXES / REOPEN / STOP / REMARK and writes one `decisions` row. A doubt between classes gives one follow-up.
  - Session confirmation (C4-3 Live decisions): a waiver, revocation or write grant in free words is confirmed by one question before anything is written.
  
  ## 4. REFUSALS, CUTS, DEAD ENDS (code refusals and their doors)
  - `start` without `--chat-language` in live work: refused, naming it (C4-1).
  - `start --follows` different or unknown: refused, door "the header's id, or omit `--follows`" (C4-1).
  - `ask.py answer` under any launch env: refused, door "put the question to the person with `ask.py ask`" (C4-3).
  - Outward write (C4-5): refused. Door depends on `FACTORY_KIND`: in the delivery launch with no live `publish` row, ask her; elsewhere, delivery after G6.P or her own request. A write under the installed package: refused, never a permit door (C4-5).
  - Secret match (C4-5 K3): refused, door "write it again with each matched part replaced by `<secret>`".
  - Comparison and night: no pass, no outward permission, no question; the write stays refused and is named in the report (C4-3, C4-5). `dead_end` never asked: `stopped` with debts named (C4-1). A launch error there is `no_move` with `cause: host_launch`, not `stopped` (C4-1 edges). Night: `doc_language` comes from knowledge, and roots come from knowledge only; an unknown root is refused (C4-1, C4-5).
  - Live: the message goes to the session for display. Comparison and night: the message goes to `<story>/runs/questions/<id>.md` for the launching model (C4-3 Modes).
  
  ## 5. STORY RECORD AND FILES (writer -> reader)
  - Record `record.py` (C4-1, C4-2, C4-3, C4-4, C4-5 name these): `launches` (launcher, before each launch) -> gates, attempt counts. `questions` (`ask.py`) -> launcher, facts. `passes` (`ask.py` only) -> exit check of the refused step. `permissions` (`ask.py` only) -> hook via `record.permitted`. `decisions` (performer, after free words) -> `run_stage.py` moves. `critic_findings`, `probes` (`critic.py`) -> fix rounds, report. `runs`, `results` (`run_tests.py`) -> critic, exit check. `evidence` (`evidence.py`) -> critic. `delivery` (delivering performer) -> X5 at exit. `outward_writes` (hook via `note_write`) -> X5. `findings` / `factory_findings` (performers, `ask.py`, launcher) -> facts. `cases` (case author) -> critic, through `sha256`.
  - Journal (`journal.py`, code): `no_move`, `test_run_start|end`, `docs_given`. Read for dedupe and reports; state is never computed from it (C4-1).
  - Project knowledge (`knowledge.py`): `stops_waived.<stop id>` (`ask.py` writes on her waiver; `run_stage.py` reads); `doc_language` (set at start; night reads it); `test_timeout_s`, `evidence_place`, `commands`, `commands.screenshot`, `stand`, `repositories`, `secret_patterns`, `publish_commands`, `raise_permission`, `knowledge:caps`. Written from her answers (`ask.py`) or by a performer for new instructions; read by `knowledge.load`.
  - Factory repo: `factory/data/questions.yaml` (forms, person classes; `ask.py`), `factory/templates/<lang>/` (fixed text; `ask.py`), `factory/data/hook-points.yaml`, `factory/data/hosts/` (`host_adapter.py`), `factory/data/runner-forms.yaml` (`run_tests.py`), the tools `run_stage.py`, `ask.py`, `critic.py`, `run_tests.py`, `evidence.py`, `host_adapter.py`, the hooks in `factory/hooks/`, and `START.md` (A19 text).
  - Story folder: `<story>/runs/<run-id>/output.txt` (`run_tests.py`; critic reads); `<story>/runs/questions/<id>.md` (comparison, night; launching model reads); `<story>/runs/probes/<probe-id>/` (byte copies; critic); `<story>/unrecorded/` (refused artifacts; agent-path closing print); `<story>/evidence/` (default; `evidence.py`).
  - Work root: `<work_root>/host-probe.json` (`host_adapter.py probe`; read only through `probe_state`); `<work_root>/project-answers/<qid>.json` (`ask.py`, critical with `--scope project`); `<work_root>/collect/words/` (`ask.py`; collector reads); `<work_root>/stories/` (headers); `<work_root>/hosts/` (assembled profiles).
  
  ## 6. NUMBERS (value, carrier as the zone names it)
  - `refusal_relaunch_max` = 2 (C4-1: "data, 2"; no file named). Relaunch 2 carries the last-relaunch line; a third identical refusal -> `no_move`.
  - `fix_rounds_max` = 2 (row `fix_rounds_max`, A13; C4-2 K4).
  - `case_returns_max` = 2 (C4-1: "data, 2"; author launches counted).
  - `test_timeout_s` default 1800 (C4-4 edges; knowledge key through `knowledge.load`).
  - `questions_max`: stage row, frame 2b; `onboard` 10, BOOT provision 6 (C4-3, C4-12).
  - `parallel_max`: C3-6 key, value not in zone. `record_lock_wait_s`, `timeout_runs_max` (A14), story cap (A1): values not in zone. K17 uses `wall_s` 1200 as a test fixture only.
  - 8 characters: minimum secret value length (C4-3 edges). 64 KB: answers stored whole (C4-3 edges).
  - 100 MB output limit; summary from the last 1 MB; print at most 20 lines (C4-4).
  
  ## 7. CLASHES
  1. C4-1, launch error: the dead-end paragraph says "A launch error stays `no_move` with its error text, never followed by another launch", and lists "a launch error" as a dead end that asks `dead_end`. The edges say, live: "the story `stopped`, computed from `probe_state`'s `launch` verdict", door "run the profile step". Live mode: `no_move` and `stopped` disagree.
  2. C4-1 header and C4-1, C4-3 citations: the header gives the plan as `forge/specs/20261125-forge2-light-factory-plan.md`. In the clone that file is not at that path; it is at `forge/archive/20261125-forge2-light-factory-plan.md`. The answer options rest on it: "answer per plan V4" (C4-1), "V4's five read so" (C4-3); also V8, V19, "plan 1а rule 8". The plan is cited as the authority for live options.
  3. Spent rounds, two outcomes: C4-1 fix round: "rounds spent ... -> `to_report`, go on"; C4-1 after_critic: "counted in F8: rounds spent -> `no_move`". Different paths; the text shows both.
  4. C4-1 edges: "unscored by C0-4 once HP-1c lands". HP-1c appears only in two draft files, not in the spec parts; a future condition with no card in the spec.
  5. C1-2 and C1-5 (C4-3 secret table; C4-5 deps "C1-5 (secret table)"; C4-5 K5 "(C1-2)"): no `### C1-2` or `### C1-5` heading in the spec part files; the only C1 card headings in part2 are C1-7, C1-8, C1-9. Named as cards, bodies not found.
  6. None seen for: "conductor", "night-mode card", "later card", "not yet built" (zero matches; positive control: "night" matched 36 times in this file).
  
  ## Trail
  - Read (absolute): /tmp/claude-0/s/375135407914/scratchpad/desc/brief.md; the part3b file in the clone, whole, in chunks; /tmp/claude-0/s/375135407914/scratchpad/l151-clone/factory/RULES.md (headings only).
  - Grep: `^### C4-` (part3b); `^#{2,4} (C[0-9]+-[0-9]+|A[0-9]+|F[0-9]+|N[0-9]+)\b` (spec folder); `^(#+ |\*\*)?C1-[0-9]` (spec folder); `Receipts|CALLERS|doc_seen|outward_permitted|group_checks` (part3); `HP-1c` (spec folder); `Refusals and doors|Text shown to a person` (factory/RULES.md); `night|conductor|later card|card to come|not yet built|night-mode card|night card` (part3b, counts); a plan search `**/*light-factory-plan*` and `forge/specs/20261125-forge2-light-factory-*.md` (Glob).
  
  ## Not done
  - Other zones, the frame, part3 and the plan were not read; references into them (frame 2a, 2c, 2e, A1 ladder, V4) are named, not checked.
  - C1-2 and C1-5 bodies: not located in the clone's part files; the frame table was not read in full.
  - RULES.md: headings only.
  - Length: the brief asks for about 1500 words, but CLAUDE.md caps a final message at 2,000 characters. This report is longer than that cap; the Lead should decide.


## t-9967HOU -- part 3b, C4-6..C4-15

  Zone digest: /tmp/claude-0/s/375135407914/scratchpad/l151-clone/forge/specs/20261125-forge2-light-factory-spec-part3b.md, from card C4-6 to the end (10 cards: C4-6, C4-7, C4-9, C4-10, C4-11, C4-8, C4-12, C4-13, C4-14, C4-15). Read whole.
  
  Cap note: CLAUDE.md gives the final message a 2,000-character cap. This brief asks for about 1,500 words. I kept the brief's length. The Lead decides.
  
  TERMS ASKED FOR (plain words)
  - Report: the document she approves at stop G6.P. C4-8 says the delivery launch uploads 'the report she approves at G6.P'. The report's content and its traceability view are defined in C3-5 and C4-1, not in this zone.
  - Delivery: after G6.P, the `report` performer, in a delivery launch (C4-1 at_stop), uploads approved cases and writes bugs (C4-8). Each item gets one `delivery` row: `confirmed`, `unknown`, `refused` or `not_sent`. The default destination is `md` under `<story>/delivery/md/`, a local preview (C4-8, C4-15).
  - Outward write: a write to another system, such as a publication. C4-8 says `md` and a project folder inside granted roots are not outward. Any other target needs a permission per item (X5, C4-8). A publication matched as a command is refused by the `outward_write` hook (C4-13).
  - Approval: her yes at G6.P covers the report. A target she named (`accept_target`), or a found folder under a product root, waits for her yes at G6.P (C4-8, A2). Her word 'read-only' closes an item: row `not_sent` (C4-8 K5). A push or CI run before the end happens only on her own request (C4-8, W-400JGZ). The launching model's answer opens no target (C4-8, D-58HOU).
  - After the story ends: the case-id check runs before each publication (C4-8). Her words go to `collect.py pack`, which packs one zip and sends nothing (C4-9). Dashboard figures come from journal and record (C4-6). Transcripts go into the zip when the story reached A1's `dead_end` (C4-9 K6). Measured runs keep record and journal for phase 10 (C4-7). The story's own closing steps are in C4-1, not in this zone.
  
  1. CARDS
  - C4-6 | Run journal (one line per event) and the dashboard that reads it. | tool `journal.py write`; tool `dashboard.py --story|--all [--rates]`; data `factory/data/dashboard.yaml` (view `factory_problems`).
  - C4-7 | Phase-4 measuring run, factory arm against free agent, plus the autonomy pair. | none: a forge measuring run (`arm.py`, `compare`, `price.py --run`).
  - C4-9 | Her free words about the factory, packed into one zip she sends herself. | skill `factory/skills/collect/SKILL.md`; tool `factory/tools/collect.py pack|words`; `ask.py ask --form collect`; data `collect-sets.yaml`, `collect-loops.yaml`, `collect-redaction.yaml`.
  - C4-10 | Secret table revised, new classes, a block row, forge commit hooks use one parser. | data `factory/data/secret-patterns.yaml`; forge hooks `secret_scan.py` (as `.next`), `pre-commit`, `pre-push`; CI `secrets` in `forge/ci-jobs.json`. Forge only.
  - C4-11 | One parser for the secret table: load, hits, redact. | module `factory/tools/secret_rows.py`; subcommand `factory secret_rows load|hits`.
  - C4-8 | Delivery of cases and bugs after G6.P, one row per item; case ids in tests. | delivery launch (`report` performer); `record.py` writes `delivery` rows; tool `factory/tools/case_ids.py check|restore`.
  - C4-12 | Onboarding: reads the project, asks at most ten questions. | `routes.yaml`, `stages.yaml` (stage `onboard`), `gate-rules.yaml` (OB.1); data `factory/data/onboarding-topics.yaml`; page `factory/craft/onboarding.md`; `run_stage.py start --route onboarding`; `ask.py ask --batch`.
  - C4-13 | Profile step for a harness the package does not ship. | tool `host_adapter.py` (list, profile set, probe, probe_state, register); `run_stage.py` clause; hooks `outward_write.py`, `secrets.py` (marker clause); data `hook-points.yaml`, `knowledge-keys.yaml`; page `factory/craft/host-profile.md`.
  - C4-14 | Install: copies the package to `<work_root>/factory/`. | `factory/tools/install.py` (subcommand `factory install --project <folder>`); receipt `<work_root>/install.json`; START.md step.
  - C4-15 | One path resolver and one project-root walk. | Go package `factory/tools/paths/`; marker folder `.light-factory/`; rows `root_from`, `command_root` in `factory/data/hosts/claude-code.yaml`.
  
  2. FLOW
  - Onboarding (C4-12): `run_stage.py start` opens route `onboarding`. The stage agent reads real files first, with no question. It writes one knowledge row per topic. Then it asks once, in one message. Answers relaunch the performer. A second onboarding asks nothing known.
  - Profile step (C4-13): before any launch, the session matches the harness, assembles a profile from its documents and runs `probe`. Receipts prove hook points. At most one registration question follows. `run_stage.py start` reads `probe_state`.
  - Install (C4-14): one command copies the package. The session then says one sentence: follow START.md.
  - Story: the journal gets one append per event (C4-6). At G6.P the person approves the report. Then the delivery launch runs (C4-8).
  - Forge commits (C4-10, C4-11): every commit scans secrets through the one parser.
  
  3. THE PERSON
  - C4-12 onboarding: one message, at most ten questions. `rules` is always asked: 'Are there other rules or policies the factory must keep?'. `commands`, `results`, `sources`, `risk` are asked when open. Her answer is stored as `answer:<qid>`. 'not now: ask me when it is needed' becomes not_applicable and is deferred. Entries are `critical` with class `team_agreement`, `access` or `risk`. Stop: critical question. The zone does not name each topic's stop.
  - C4-13 step 4: one critical question: 'write the printed registration lines into <place>?'. Options: `write` (a trust prompt may show) or `leave` (checks at each step end; not asked again). If `ask.py` refuses it, the session shows the lines once.
  - C4-13 probe: the session performs marker actions. A trust prompt can hold the headless child, and that is told once.
  - C4-9 collect: `ask.py ask --form collect` shows two free questions in one message. Either, both or neither may be answered. This is a non-blocking question. She reads the pack summary and sends the zip herself.
  - C4-11 and C4-9: a broken project secret row asks a critical question, `--about knowledge:secret_patterns`.
  - C4-8: an unreachable target or her 'read-only' word leaves the preview and a `not_sent` row.
  - G6.P: the report approval. Its stop class is not stated in this zone. Estimate, not verified: 'before an outward write'.
  - C4-14 R5: a story is in flight. A critical question, class `risk`, options `install_over` or `wait`.
  
  4. REFUSALS, CUTS, DEAD ENDS
  - C4-8 case-id check: exit 1 names each path with its door. Exit 2 (`unknown`) gives an A28 tool_error. A changed case file is refused, row `not_sent`.
  - C4-6: `cap_warning`, `cut`, `cap_raise` events. Frequent cuts of a stage show in `factory_problems`.
  - C4-9: unreadable packing or secret table: refusal, door 'install the factory again'. Residue at the read-back: archive deleted, critical question. A file over the cap becomes an index row `over_cap`.
  - C4-10: broken table or missing executable: `Cannot`, door 'restore secret-patterns.yaml' or the host build. Scan over 120 s (pre-commit) or 300 s (pre-push) is a refusal.
  - C4-12: broken topics file refuses only route `onboarding`. Never answered gives `held`. Over ten topics, the rest get `first_need`.
  - C4-13: no matching profile, or a harness below the floor, goes to the agent-led path. A launch error runs `probe --stale`.
  - C4-14: R1 to R9, each with a door. R6b (a cut install) goes by `--after-cut`.
  - C4-15: no marker gives `no root: walked <start> .. <top>`. Paths outside granted roots give `outside`.
  - Comparison: C4-8 writes `md` under the clone only. The launching model answers (C4-12). Profile commands are refused (C4-13). No install inside a run (C4-14).
  - Night: C4-8 writes `md` only at the place A2 holds. C4-12: the model answers a stop by option id only. C4-13 and C4-14 refuse the same as comparison.
  - Dead ends: C4-9 K6 names A1's `dead_end` question. The wording of that question is in A1, outside this zone.
  
  5. STORY RECORD AND FILES
  - `<story>/record.yaml`: written by `record.py` (C3-1 fields, C4-8 `delivery` rows). Read by install (C4-14), dashboard (C4-6), collect (C4-9), case_ids (C4-8).
  - `<story>/runs/journal.jsonl`: written by `journal.py write`. Read by dashboard and by `collect.py pack` (to its last newline).
  - `<story>/delivery/md/`: written by the delivering performer (C4-8). Read by the person as preview.
  - `<work_root>/collect/words/*` and `collect-<stamp>.zip`: written by `ask.py answer`, `collect.py words`, `pack` (C4-9). The person sends the zip.
  - `<work_root>/hosts/<id>.yaml`: written by `profile set`, read by `host_adapter`. `<work_root>/probe/` and `host-probe.json`: written by `probe`, read by `probe_state` and `run_stage.py` (C4-13).
  - `<work_root>/install.json`, `factory/` (P), `factory.previous/`, `factory.incoming/`: written by install (C4-14).
  - Knowledge keys (`knowledge.yaml`): `closed_points` (agent writes her word), `hook_registration.<place>` (from her answer), `secret_patterns` (her word only, C4-12), `accept_target`, `case_id_form`, `work_root`, `stops_waived`, `marathon_minutes`, `caps`.
  - Repo files: `factory/data/secret-patterns.yaml` (commit; read by the parser); `factory/data/hosts/claude-code.yaml` (C4-15, created by C4-5); `factory/data/onboarding-topics.yaml` (C4-12 is the only writer); `factory/RULES.md` Delivery section (C4-15).
  
  6. NUMBERS
  - `questions_max` 10 and `parallel_max` 1: `stages.yaml`, row `onboard` (C4-12).
  - Ratchet `gate_rules`: ceiling 50, applied 45, after OB.1 46: `forge/budgets.json` (C4-12).
  - `probe_timeout_s` 300: `hook-points.yaml`, row `launch` (C4-13). Version command cap: 10 s (C4-13).
  - Secret decode limits: `unescape_rounds` 8, `percent_rounds` 3: key `decode` in `secret-patterns.yaml` (C4-10, C4-11).
  - Secret values of 8 or more characters are matched; 7 are not (C4-11 K2). Carrier: `stand` values and `secret_patterns`.
  - Collect file cap 16,777,216 bytes: 'a data row' (C4-9); the file that holds it is not named.
  - Scan timeouts 120 s and 300 s: hook code, not data (C4-10).
  - `marathon_minutes`: a knowledge key (C3-6); the 20-minute value is a test fixture (C4-6 K2).
  - Measured runs: six (C4-7 K1); target 2x wall and tokens, ceiling 5x (C4-7).
  - Install refusals R1 to R9 (C4-14).
  
  7. CLASHES
  - C4-14 R8 says 'fix or remove `<work_root>/knowledge.yaml`'. C4-15 says 'from the marker's `knowledge.yaml`' and keeps `.light-factory/` fixed. The two locations disagree.
  - C4-9, C4-10 and C4-11 cite `forge/specs/20261130-collector-card-draft.md` and `forge/specs/20261130-factory-problems-apart-draft.md`. C4-15 cites `forge/specs/20261209-pathres1-path-resolver-draft.md`. In the clone these three files are under `forge/archive/`, not `forge/specs/`.
  - C4-8 'Delivers: no tool' sits beside an owned tool `factory/tools/case_ids.py`. The Delivers line means `export_md.py` only, but it reads as no tool at all.
  - C4-14 says 'install.py' but the owns line gives a Go package `factory/tools/install/` and `install_test.go`.
  - C4-7 K3 bans keys matching `price` or `tariff` in any JSON, JSONL or YAML file in the copied folder. Its Delivers writes 'price per run ... from `price.py --run` ... with tariff date' into that folder. The format of `price.py` output is outside this zone. If it is JSON or YAML, the two collide.
  - C4-13 deps: 'A10 (amended later by HP-1b; until then `register --write` refuses)'. A pending dependency, not checked.
  - Conductor, 'waits for the night-mode card', plan file as live: none seen. The search had a positive control (it matched 'waits for' and 'ruling Ж').
  
  Trail: Read the brief (scratchpad desc/brief.md); Read the spec part3b in chunks, all of it. Grep `^### C4-` (15 headings); Grep `.` count (281 lines); Grep case-insensitive `conductor|night-mode|night mode card|plan file|waits for|ruling Ж|ruling З` on the spec part3b; Grep `night` count; Grep `[Rr]eport` on the spec part3b; Grep `^#+ .*(HP-1|PN-2|OB-1|SD-1|GQ11|F-PR1|A37|C2-8|C0-4|...)` on `forge/` (archive only, not used); Grep `^### (HP-1|OB-1|PN-2|C2-8|C0-4)\b` on `forge/specs` (hits in part2 and part2b, not read); Glob for the six cited draft names under `forge/`; Glob `forge/specs/2026{1130,1209}-*`.
  
  Not done: I did not read the other spec parts, so the card ids and rule ids cited here (A-, C0-4, C2-8, HP-1b, PN-2, OB-1, W-, D-, F-, SD-1) were not checked for existence. I did not read the archive drafts' bodies. I did not verify any live state; this is a spec digest only. I did not judge the design. C4-1 (story stages and at_stop), C3-1, C3-5 and A1 are outside the zone, so the stop classes, the report content and the `dead_end` question are not described.


## t-9968HOU -- parts 4, 4-2, 4-3

  ZONE DIGEST: part4, part4-2, part4-3 (amendment to the light-factory spec, phases 1-4). Root: /tmp/claude-0/s/375135407914/scratchpad/l151-clone. Read whole: forge/specs/20261125-forge2-light-factory-spec-part4.md, ...part4-2.md, ...part4-3.md. These cards amend other parts; I did not read the frame or those parts. Card ids below are the keys.
  
  1. CARDS (id | what it is | built as)
  - A1 | Caps per launch; 80% warning, 100% cut, kept rows stay | data f/data/launches.yaml; tool run_stage.py; context.py names caps; journal cap_warning, cut, cap_raise; knowledge key caps
  - A2 | Product source read-only; writes only under test roots, work_root, approved test-file paths, or a person-set project place | hook outward_write; tool world.py (snapshot, story-created listing); permissions row via record.permitted; gate X5; knowledge repositories, docs_place, evidence_place
  - A3 | Any stage may write a requirement; a late one after plan approval sends a shortfall to plan with no new stop | rule text in stage pages; record.py add; run_stage.py asks at exit (section new_requirements); gate G6.4
  - A5 | First stop: one understanding document with assumptions, approved in the chat language | page (sources performer writes it); docs_build.py facts --doc understanding; ask.py --form approve; run_stage.py start --chat-language
  - A6 | Documents in English until she sets doc_language; every chat text through one rows file | ask.py ask --lang; exit_check.py predicate chat_rows_match (gate D4); knowledge doc_language
  - A7 | Mocks: a substituted side needs a mock under a mock_base and a named answer source | gate G4.6 (mock_sourced) in exit_check.py; knowledge mock_base; facts "checked on real" / "checked only on a mock"
  - A8 | Every hunk of the change gets an id; the plan must name each | tool world.py hunks --story [--base]; gate G3.5 (hunks_named); diff_hunks rows; knowledge change_ref
  - A9 | Stand probe; build recorded per run; a green counts only on the current build | tool stand.py probe --story [--variant]; run_tests.py and evidence.py record product_build; gate G6.2 (result_per_obligation); knowledge stand
  - A10 | Outside text is data, never a right; listed keys need her own tool-written answer | context.py fences; knowledge.py set refusals; ask.py; knowledge-keys list; sets_keys road only in run_stage.py approval move
  - A11 | Host and gateway settings are the project's; the one write is the hook registration fragment after her yes | host_adapter.py register --write; ask.py question
  - A12 | Tool scope per launch kind and stage: read, write_work, write, exec, web | data launches.yaml column tools; host_adapter.launch_line; hook outward_write
  - A13 | Critic fix rounds; each finding gets a mark; stuck findings go to the report | critic rules; data fix_rounds_max (frame 8, value 2); profile model_rank
  - A14 | After a test-run timeout: a second timeout on the same obligations is a dead end | run_tests.py --timeout; data timeout_runs_max (value 2); run_stage.py stage clock
  - A15 | Reference (etalon): optional expected-result source with a ladder; none reached -> question; the factory builds no reference | rule text in check-selection page (C2-3); expectation rows (C3-8)
  - A16 | After a red, each change to its test file needs a test_changes entry | tool world.py test-diff --red; run_tests.py snapshot tests_snapshot; gate G5.4 (test_changes_entered)
  - A18 | After compaction a reminder prints story, stage, record path; never blocks | hook f/hooks/after_compaction.py; hook-point after_compaction
  - A19 | Session start: run the shipped executable, install, host profile, then a route | page f/START.md; executable factory/bin/<goos>-<goarch>/factory (version, install --project, host_adapter list|profile set|probe|register); run_stage.py start
  - A20 | Manual-pass report with tool-recorded evidence | carried into C3-5 default items and C4-4 capture command commands.screenshot
  - A21 | A due rule must have a page | pages_check.py (How checked generation, C2-1); rows.py W1 (C3-2)
  - A22 | Critic probes never write product code (value, mock-answer, or inversion probes) | critic rules; probes rows with method; path check by A2's matcher
  - A23 | G4.1 keeps the link, drops the order | gate G4.1 (live_ref) in exit_check.py
  - A36 | Explore: one capped look after product (and at reds on a goal row); never holds the route | run_stage.py launches; data launches.yaml row explore; exit_check.py --launch explore; facts item "Looked at beyond the requirements"; exits row
  - No card here: A4 (merged into A26, not in these files), A17 (folded into C4-6 and C3-1). A24, A25, A26-A35 are cited by "amended by" lines but are not in these three files.
  
  2. FLOW
  Six stages: sources, product, plan, tests, reds, report. Explore runs once after product; a delivery launch runs after G6.P at report (A1, A12, A36).
  1. Start: session reads START.md, runs the factory executable, installs, sets the profile, starts a route (code, A19).
  2. sources: performer writes the understanding document and rows file; stop G1.P (A5).
  3. product: G2.1 health check; a missing stand gives "no environment" with an attempt (A9).
  4. explore: launch writes a goal and looks; exit judged by code on its own rows; route goes on (A36).
  5. plan: performer writes the test plan; stop G3.P; approval writes repositories and mock_base (A2, A7). A late requirement after approval sends a shortfall to plan, no stop (A3).
  6. tests: performer writes tests; critic runs probes (A22); gates G4.1, G4.6 by code (A7, A23).
  7. reds: red runs; G5.4 checks test changes (A16); optional explore if a goal row exists (A36).
  8. report: performer and critic; gates G6.2, G6.4; report stop G6.P (A9, A3).
  Each stage exit is judged by exit_check.py; a stage moves on when its rules are met. Launches are run by run_stage.py; the agent of each stage does the writing (A1, A12).
  
  3. THE PERSON
  - G1.P understanding approval (sources and understanding): she sees the document and assumptions; answers approved, fixes, or partial. approved confirms all assumptions; partial names struck lines, which are staled (A5).
  - Chat language: set once at start (A5).
  - G3.P test plan approval (test plan): approval writes the test roots and mock base; the outward-permission question rides this message (A2, A7). A waiver by key stops_waived is her answer only (A10).
  - G6.P report stop: she sees the report; a status-changing answer sends it back to the performer and back to G6.P, never waived (D-38) (A3).
  - Late requirement at a stage exit: one bug_or_not question, section new_requirements; options named in A3: is_requirement, not_requirement, decide_later; free words go to the performer. Non-blocking (A3).
  - Mock base missing: one critical question proposing a base (A7, F75).
  - First test write with no tests root: one critical root question (A2).
  - Outward write: question with permits; answers allow or go_on_without; asked once per story (A2, A10).
  - dead_end question (after 2nd cut, story cap, or a refused launch): options retry (her number may raise the cap), go_on_without where the rule allows a pass, stop (A1). Not one of the five stop categories.
  - Runner missing: "allow it" or "go on without the runner" (A19).
  - Hook registration in a product repo: write or leave; her no is kept (A11, A10).
  - Build confirmation: her word confirms a build for a row (person_confirmed, A9).
  - Live instruction: a noted question (A19). Explore raise: her raise of the explore row (A36).
  - Non-blocking questions: late requirement (A3); explore looks (A36).
  
  4. REFUSALS, CUTS, DEAD ENDS
  - outward_write refuses a write. Door: ask with permits, or record it / use the writing stage (A2, A12).
  - knowledge.py set refuses a non-person source. Door: ask.py ask --form critical --about knowledge:<key>. Refused for sets_keys keys: door propose it in the document (A10).
  - rows.py refuses a launch if launches.yaml or fix_rounds_max is absent; cap 0 or negative refused (A1, A13).
  - Refusal relaunches capped by refusal_relaunch_max, then no_move (A1).
  - Cut: first cut relaunches with the rows and debts named; second cut on the same debts -> stopped and dead_end question (A1). Rows written before a cut are kept (A1).
  - Story cap at 100%: running launch finishes, no new launch, dead_end naming the cap (A1).
  - Explore: cut ends it, no relaunch. X1/X7 debts end as "ended: debts" and nothing is asked; open X3/X5 debt -> no_move and dead_end (A36).
  - Second test-run timeout on the same obligations -> dead end (A14). Critic's last round keeps fixes and sends open findings to the report (A13).
  - Install refusal: a question through ask.py; continue from the copy; never the agent-led path (A19).
  - Launch error or a blocked setting -> no_move -> stopped with dead_end (A1, A11).
  - Comparison: no cap raise; no permission asked, write refused and named in report; launching model answers by option id from answers/; mock base and roots written before launch by arm.py prepare; stopped at dead ends (A1, A2, A7, A12).
  - Night: the launching model answers by option id only; its answers never raise caps, write knowledge, open roots, or allow rewrites; approval writes no knowledge row; stopped at dead ends (A1, A2, A3, A36).
  
  5. STORY RECORD AND FILES (writer -> reader, where the zone says)
  - sources rows, assumptions rows: sources performer -> G1.P, facts items.
  - understanding document at docs_place: sources performer -> person, docs_build.py.
  - requirement rows (REQ): any stage -> G6.4, facts "Added after approval".
  - questions and answers: ask.py -> knowledge answer: source, G6.4.
  - findings rows: plan performer (where_tests), explore (kind beyond), critic -> G3.P approval copy, explore X1.
  - diff_hunks rows: plan performer -> G3.5.
  - expectations, test_changes entries: reds / tests -> G5.4.
  - probes rows: critic -> G4.5 count.
  - runs and evidence rows: run_tests.py, stand.py, evidence.py -> G6.2.
  - permissions rows: ask.py from her answer -> record.permitted, hook, X5.
  - exits rows: run_stage.py (explore outcome) -> facts.
  - passes rows: ask.py -> gates.
  - answers/ folder: comparison only, launching model.
  - <work_root>/project-answers/<qid>.json: ask.py, when no story.
  - Project knowledge (knowledge.py): repositories, mock_base (approval move); caps, doc_language, work_root, stops_waived.<stop> (person only); stand (found or person); docs_place, evidence_place (person outside roots); change_ref.
  - Factory files (not built yet, readers per part4-3 section 6): data/launches.yaml (run_stage, context, host_adapter, outward_write, rows.py, dashboard); record-schema.yaml; stages.yaml; gate-rules.yaml; runner-forms.yaml; person-docs.yaml; questions.yaml; expectation-sources.yaml; knowledge-keys.yaml; hook-points.yaml; host profile. Writers of these are the build, not the stages (zone does not name a writer).
  
  6. NUMBERS (value -> carrier)
  - warn at 0.8 -> launches.yaml warn_at (A1).
  - Default for most launches: 1200 s wall, 300000 context tokens, 80-turn watchdog -> launches.yaml (temporary) (A1).
  - explore: 600 s, 100000 context tokens, 30-turn watchdog -> launches.yaml row explore (A1, A36).
  - story wall: 5 x free-arm baseline in measuring runs (C0-5); user projects 6 x stage wall cap, 2 h -> launches.yaml (A1).
  - fix_rounds_max = 2 -> frame 8 data row (A13).
  - timeout_runs_max = 2 -> frame 8 data row (A14).
  - Cuts: 2 per debt set before the dead_end answer -> rule text, no data key (A1).
  - refusal_relaunch_max -> named in A1, value not in zone.
  - build_identity_timeout_s -> C3-6, default not in zone (A9).
  - run_tests.py --timeout -> default 1800 s named (A14).
  - Gate budget 50 (since W-409JGZ) -> carrier not named in zone (part4 section 1).
  
  7. CLASHES
  - A5: "waivable by her standing word (S1)"; A10: "a stop is waived only by her answer (C4-3)". Tension, not resolved in zone.
  - A11 writes "host_adapter.py register --write"; A19 writes "factory host_adapter register --write". Same command or not is not stated.
  - Pointers: C0-4, C0-5, C1-8, C2-1..C2-8, C3-1..C3-8, C4-1..C4-15, B5 all exist as headings in parts 2-4b. SD-1, S12, N9 not checked (no headings found in the search).
  - Headings numbered 3 and 5 are absent from these files; no reference here points to them.
  - "conductor", "night-mode card", "plan file as live document": none seen.
  
  Trail: Glob forge/specs/20261125-forge2-light-factory-spec-part4*.md; Grep count and heading patterns "^#{2,4} " and "^### (A\d+...) " in the three files; Grep clash patterns (section N, conductor, night-mode card, plan file, TODO, not built, moot, removed) in part4*.md; Grep card-heading pattern "^#{2,4} .*\b(C[0-4]-\d+|B\d+|SD-\d+|X\d+)\b" in forge/specs/20261125-forge2-light-factory-spec*.md. Read: the brief; part4.md, part4-2.md, part4-3.md (all lines).
  
  Not done: The frame file, parts 2-4b and 5 were not read; amended card bodies were not compared; SD-1, S12, N9, X1-X7 definitions not verified; gate budget carrier, refusal_relaunch_max value, build_identity_timeout_s default not in zone. The stop category for G6.P and the dead_end question are not named by the zone, so I did not map them to the five categories. CLAUDE.md caps a final message at 2,000 characters; the brief asks for about 1,500 words, so I followed the brief. The Lead should decide which governs.


## t-9969HOU -- parts 5, 7

  Zone digest: part5 (A25, A24 stub; B14 skipped) and part7 (A27). Both files read whole. Everything below is spec text. Nothing is built.
  
  1. CARDS
  - A24 | Stub only. Its look-beyond rules live in A26 (outside my zone). | built as: none, pointer.
  - A25 | A manual test pass leaves its script behind. The script is copied, re-run once by the test runner, and handed over as a regression check. | built as: not built, deferred to the last phase (owner's word, 26.11.2026). Planned homes: `evidence.py replay` (new subcommand); `run_tests.py run|record --replay`; record-schema `evidence` kind `replay`, `results` fields `replay`/`no_replay`, `runs.replay_of`; red-causes row `unclear`; questions section `unclear`; G4.2 manual branch; critic criterion G4.C; craft pages and their examples.
  - A27 | The thin pass: one story, one planted defect, the shortest run from sources to a checkable test report, measured against a free agent before any gate beyond data presence. | built as: not built. Planned homes: `arm.py prepare --seed`; three gate rows X1, X7, W1 in `gate-rules.yaml`; `exit_check.py` predicates `row_or_empty`, `knowledge_outcome`; `rows.py walk`; `run_stage.py start|next|resume`; `ask.py ask|answer` (form critical only); `record.py`; `docs_build.py facts --doc test_report`; `dashboard.py` view `thin`; hooks `outward_write`, `secrets`; output `measure/runs/thin-pass/result.md`.
  
  2. FLOW
  A25:
  1. The performer passes a manual case by a command that can repeat. The script is drafted under work_root.
  2. The performer calls `evidence.py replay`. Code scans for secrets, copies the script byte for byte, writes sha256 and an evidence row.
  3. In the same launch, `run_tests.py run --replay` runs the stored copy once. A matching runner form gives results. No form means exit code: 0 green, non-zero red. An actions-only replay stays `pending`.
  4. A red replay is sorted by cause. Stand or login: `environment`. Step not found: `test_error`; the performer re-passes by hand, and if the feature works it rewrites the script and reruns, with no person. Expectation not met: `product_bug`, and a bug draft goes to the person. Unclear: row `unclear`, and a question goes to the person.
  5. A case that cannot repeat gets `no_replay: <why>`. That meets G4.2.
  6. At the tests exit, G4.2 demands tool evidence plus a replay or a `no_replay`. Neither is a debt.
  7. The test report lists each live replay under "Replays to keep as regression".
  
  A27:
  1. `arm.py prepare --seed` plants one patch in each run's own clone and folds it into HEAD. The key never enters the clone.
  2. The launcher walks six stages in `mode: comparison`. Every stage has `critic: none`, `stop: none`, and empty exits, except X1 and X7 at exit. W1 runs at CI.
  3. X1 at exit: each read section is written or `empty:`. X7 at exit: each knowledge entry given has an outcome row. A miss is a debt, then a relaunch.
  4. A red with cause `product_bug` gives a bug draft. No red gives `empty: no_reds`.
  5. The report performer writes the test report and records a `delivery` row through `record.py`.
  6. A fresh critic holding the key judges seed caught or missed. Code never judges it.
  7. Portions: one commit and one run each. Deltas are taken against the last accepted run.
  
  3. THE PERSON
  A25:
  - Bug draft from a `product_bug` replay (card cites G5.P). Stop: bug or not.
  - `unclear` replay: question in section `unclear`, options `bug`, `not_a_bug`, `decide_later`. Her own words are kept verbatim. Stop: bug or not. Comparison: answered from answers/ by option, else open. Night: goes with its stop to the launching model.
  - Secret hit where the value must stay: `ask.py ask` with permits `secret_write`. A yes stores the script and prints the permission row id. No stop class named.
  - Dead end after the rewrite limit: a `dead_end` question naming the obligation; `retry` adds one rewrite. No stop class named.
  - Handover: she reads "Replays to keep as regression" and decides whether they join the project regression suite (P24). Expectations are checked at handover. She may run a stored script herself.
  - Non-UTF-8 script at outward delivery: refused. Stop: before an outward write.
  
  A27:
  - The owner answers two things before the measuring run: her story and the tests-root words. The Lead asks in one question. Silence is no answer, and no fallback is taken.
  - The operator is the launching model, answering from answers/ only (C0-5). It is not the person.
  - The critical question is non-blocking. The performer goes on with an assumption row, and the report lists it as an open question.
  - She reads the test report. A bug draft in it reaches her.
  - No stop exists in the thin contour: every row is `stop: none`.
  
  4. REFUSALS, CUTS, DEAD ENDS
  A25:
  - Secret in script: refused, pattern id named, nothing stored. Door: read it from an env var (`--needs-env`), or ask for `secret_write`.
  - Empty script: refused "nothing to record". Door: write `no_replay`.
  - `--command` without `{file}`: refused. `--expects` naming a missing or stale row: refused.
  - Missing env name at replay: run does not start, results `setup_stopped`, cause `environment`.
  - Replay timeout: A14's status `timeout`. A second timeout gives `no_move`, then `stopped` with the dead-end question.
  - Rewrite limit reached: `no_move`, the replays and the manual verdict kept. Comparison or night: `stopped`, named in the report. Writing `no_replay` first ends the loop without a question.
  - Comparison: no pass, no outward permission, no new root.
  A27:
  - X1 miss: door is row, `empty:` or `passes`. Relaunch, counted in `returns`.
  - X7 miss: door is the outcome row, or `not_applicable` with why.
  - No gate rule due: exit 3, `unknown`, `stopped` named.
  - Refusal relaunch: `refusal_relaunch_max` 2. Cut rung 1: relaunch. Rung 2: `stopped`, `not reached at <stage>: cut`.
  - Seed patch does not apply, or the clone folder exists: refused, no run.
  - No tests root: every test write refused, `not reached at tests: no launch-time tests root`.
  - No red: `reached, seed missed`.
  - Unbuilt card file: one `not built` line at `start`, nothing in the report.
  - Environment fault: `unmeasured`, rerun.
  - The thin pass is comparison mode throughout. Night mode is not mentioned.
  
  5. STORY RECORD AND FILES
  A25:
  - `<story>/evidence/<id>/` (or `evidence_place`): byte copy. Written by `evidence.py replay`. Read by `run_tests.py --replay` and handover facts.
  - record `evidence` kind `replay`: written by the tool. Read by G4.2, `run_tests.py`, `docs_build.py facts`, critic.
  - record `results` `replay`/`no_replay` and `runs` `replay_of`/`wall_s`: written by performer and `run_tests.py`. Read by G4.2 and the test report.
  - `questions.yaml` section `unclear`; `red-causes.yaml` row `unclear`: package data.
  - `secret_write` permission row: written by `ask.py`, read by `record.permitted`.
  - `secret-patterns.yaml`: read by `evidence.py replay`, unchanged.
  - Craft pages (manual-pass, regression, red-analysis, bug, report, test-case examples): written by factory authors, read by performers.
  A27:
  - `measure/runs/thin-pass/`: run rows, judgments, labels, `result.md`. Written by the Lead; read by the Architect on a loss.
  - `key.yaml`: written by the Lead before the first run; read by seed judges only.
  - `answers/tests-root.md` and the story file: written by the owner (via the Lead), read by `arm.py prepare`.
  - record `delivery` rows: written by `record.py`; read by the reach bar.
  - The clone's `knowledge.yaml`: written by `arm.py prepare`; read by `context.py`, `exit_check.py`, `run_tests.py`, the outward hook.
  - `gate-rules.yaml` (three rows) and `stages.yaml` thin values: read by `exit_check.py`, `rows.py`.
  
  6. NUMBERS
  A25:
  - `replay_rewrites_max` = 2. Carrier: frame section 8 data row (named in part5; frame file not read).
  - `evidence_place` default `<story>/evidence/` (C3-6, S2).
  - Stand secret values of 8+ characters refused; 7 not. Carrier: C4-11 K2.
  - Gate rows: 42 + 5 = 47 of cap 50, `forge/budgets.json` key `gate_rules`. A25 adds none.
  - No script size cap.
  A27:
  - Three thin gate rows (X1, X7, W1); cap 50, same carrier.
  - `refusal_relaunch_max` 2 (C4-1 node; file not named here).
  - `portion_rows_max` 8 and `thin_spread_max_share` 0.25: both in `result.md` parameters, both temporary.
  - Wall and tokens ratios: target 2, ceiling 5, against the free-seeded mean. Carrier: `result.md` bars table.
  - Runs: two factory, two free-seeded, two unseeded control (C0-5). A third thin run only if spread exceeds 0.25.
  - One seed: caught 1 of 1 per run. False alarms 0. Factory questions 0.
  - Six stages.
  
  7. CLASHES
  - A25: part5 section 1 says "A25 (new, factory phases 3-4)". Its STATUS line says "deferred to the last phase by the owner's word". Quote 9 words each.
  - A27: section 5 lists C2-6 and C4-7 as changed. The amends list names neither; C4-7 appears only in a deps row.
  - A24/A26: part5 section 6 says the overview page "draws the explore step after stage 2 -- stale after A24". The step is described as live.
  - A27: "`repositories` unknown at launch" uses a key name no other line defines.
  - Pointers checked: C4-11, C4-15, C4-9, A9, A14, A21, A36, B17, B18, B19, C2-7, C4-8, A13, A22 all exist as headings. The rest of my zone's pointers were not checked.
  
  Not done: B14 skipped as briefed. I did not read cards outside my zone (A26, C4-1, C4-3, C4-11, frame file), so their wording is not checked. I did not check outside cards' amends lines. Length note: the brief asked for about 1500 words. CLAUDE.md Worker duties caps a final message at 2,000 characters. This digest is longer than that cap. I followed the brief; the Lead should decide.


## t-9970HOU -- part 6, A26

  ZONE REPORT: card A26 of /tmp/claude-0/s/375135407914/scratchpad/l151-clone/forge/specs/20261126-forge2-light-factory-spec-part6.md (commit 7425eb3). The file ends at line 227. What follows is what the text says now, not live state. B15 was skipped as the brief says.
  
  1. CARDS
  - A26 | The look beyond the requirements: stage 2's shallow look, the analyst's look at `reds`, questions and proposed tests, and the rule that every look, nothing-found and opened place leaves a record. | rule text (told at entry, per page); tool `record.py` (add, revise, empty with `--reason` and `--tried`); tool `exit_check.py` (X1, X4, G3.1, G5.1, G5.3); tool `context.py` (prints the look lines); data `stages.yaml`, `record-schema.yaml`, `empty-outcomes.yaml`, `gate-rules.yaml`, `red-causes.yaml`, `reasons.yaml`.
  - C2-1 | Craft-page registry gains a `data` column (deep-look hands `perturbations`). | data `craft-pages.yaml`; tool `pages_check.py`.
  - C2-3 | `check-selection` page gets the question rules and the look places. | page `check-selection.md`.
  - C2-4 | `exploration.md` becomes the shallow first-look page; new `deep-look.md`; new `stand.md`; new four-axis data file. | pages `exploration.md`, `deep-look.md`, `stand.md`; data `f/data/perturbations.yaml`.
  - C2-5 | `red-analysis.md`: root cause, look around, one bug per cause, duplicate search, cases, reruns. | page `red-analysis.md`; examples in `bug.md`.
  - C2-6 | Seeded sets: `red-grouping` (four tasks) and the three MyBooks cart bugs (F116). | fixtures under `measure/seeded/red-grouping/`.
  - C3-1 | Record fields: `findings` (kind, outcome, question, reason, seen, bug, around), `nothing_beyond`, red and bug fields. | data `record-schema.yaml`, `empty-outcomes.yaml`; tool `record.py`.
  - C3-2 | Craft set per stage and the context lines. | data `stages.yaml`; tools `rows.py` (W1 filter), `context.py`.
  - C3-3 | Gate predicates: X4 widened, `no_unresolved`, `answered_ref`, G5.1, G5.3, flaky needs; reason `stopped at a cap`. | tool `exit_check.py` (`--launch explore --stage <s>`); data `gate-rules.yaml`, `red-causes.yaml`, `reasons.yaml`.
  - C3-5 | Report facts list "Looked at beyond the requirements" and a Product bugs item. | tool `docs_build.py facts`; examples in `report.md`.
  - C3-6 | Project axes and flaky policy are knowledge entries; no key. | `knowledge.py add` (`applies`, `scope: project`); printed by `context.py`.
  - C3-8 | `common_logic` dropped; `person_word` needs an answered question; `other` limited. | gate G3.1 in `exit_check.py`.
  - C4-1 | Plan-stop move (approved, partial, fixes) and the explore exit. | tool `run_stage.py`.
  - C4-3 | `bug_or_not` sections `beyond` and `proposed_tests`; `ask.py answer` writes the requirement row. | tool `ask.py`.
  - A1 | `launches.yaml` explore row: stage `reds`, caps. | data `launches.yaml`.
  - A12 | Tools row: explore only at `reds`; product unchanged. | data.
  - A36 | Goal row `findings`, `kind: beyond`, `about: plan:exploration`; starts the explore launch at `reds`. | record.
  - A28 (d) | Word `handed` and `--why`. Text is in another part, not in this zone.
  
  2. FLOW
  1. Stage 2 (`product`). The performer looks as a free agent, shallow, inside the stage's caps (A1). Each look is written as a `findings` row (`kind: beyond`) when made. A suspicious look is asked (non-blocking). At exit, X1 needs one beyond row or a `nothing_beyond` with its reason; X4 needs no live `open` place. Code checks that the record exists, never how the look was done (AR-29). Then `plan` launches. No explore launch runs after `product` (A26 K28).
  2. `plan`. Expectations are written. Proposed tests go to "Questions to the team". Expectation kinds are checked at exit (G3.1). `plan` never waits on an open beyond question.
  3. Test-plan stop (G3.P). Approve, partial or fixes. On approved, `run_stage.py` revises each linked `none` expectation to `person_word`. On partial, struck rows go stale. On fixes, nothing changes.
  4. `tests`. Writes checks, may hand a suspicion to `reds` (`handed`, A28 (d)), uses deep-look.
  5. `reds` (analyst). Per red: root cause with `tells_apart`, look around, duplicate search, `bugs` rows with manifestations, cases, reruns per the flaky policy. The explore launch at `reds` starts from its goal row, with pages exploration and deep-look and the axes. Its exit covers its own rows only. The `reds` exit checks X1 for `reds`, the handed answers, and G5.1 and G5.3.
  6. G5.P. The person reads cited runs, root causes and drafts (A26 names this stop but gives no answer options).
  7. `report`. Facts list "Looked at beyond the requirements" in two groups, "at stage 2" and "at stage 5", plus Open questions. Product bugs lists `known_bug` reds. G6 critic reads the section and the drafts at G6.C. The person reads at G6.P before any outward write.
  
  3. THE PERSON
  - Test-plan stop (G3.P): sees "Questions to the team" and the expectations; answers approve, partial (strikes rows) or fixes. Approve upgrades linked expectations to `person_word`; partial stales struck rows; fixes changes nothing. Critical.
  - `bug_or_not` section `beyond` ("should it be so"), raised by a stage-2 or stage-5 look. Options: `bug`, `should_be_so`, `intended`, `decide_later`. Non-blocking at stage 2. `should_be_so` makes `ask.py answer` write the requirement row. `bug` makes a bug row, with an autotest by default unless a project norm says otherwise. `intended` closes the finding. `decide_later` leaves it open, with no requirement and no test.
  - `bug_or_not` section `proposed_tests` (after approval). Options: `write`, `do_not`, `decide_later`. `write` writes the requirement row, so G3.1 is met.
  - G5.P drafts (bug or not): sees each red's cause and evidence, each draft's manifestations, links, duplicate search and look around. A red already filed (`known_bug`) with no draft raises no stop; it is read in the Product bugs item at G6.P.
  - G6.P: reads the "Looked at beyond the requirements" section, Open questions and `left open` lines before anything outward.
  - Unanswered beyond or proposed questions at the report stop go to Open questions: no requirement, no test.
  - Comparison mode: answers are read from `answers/` by option id, else left open. No pass, no outward permission. Night mode: the questions go with the stop to the launching model (C4-3), answered by option id, never a pass, else open.
  
  4. REFUSALS, CUTS, DEAD ENDS
  - `record.py empty --kind nothing_beyond` without `--reason`: refused (K1).
  - `outcome: bug` where the stage writes no `bugs`: refused. Door names `bug_or_not` section `beyond`; at `product` or `tests` it adds "or hand it to reds (A28 (d))". Explore launch: refused with door `asked`.
  - `seen` other than `present` with `outcome: matched`: refused; door is to change the outcome or drop `seen`.
  - A dangling `linked`, `from`, `bug` or `around` id: refused by `add`.
  - `handed` written by `reds`, `report` or the explore launch: refused (A28 (d)).
  - `--launch explore --stage product`: exit 2, naming `reds`.
  - Debts at exit (never mid-stage): X1, X4, G3.1, G5.1, G5.3, each with its door.
  - Stage-2 cut at cap: written rows kept. Relaunch block closes the look: each open place is revised to `not_done`, reason "stopped at a cap". A second cut is A1's dead end (C4-1). The open place stays an X4 debt of `product`.
  - Explore cut: no relaunch. Open places listed `left open: stopped at <cap>`. The `reds` filter stays owed.
  - Explore refusal after `refusal_relaunch_max` relaunches: `ended: debts X4 <ids>`. Route goes on; nothing asked.
  - `reds` refusal after relaunches, or a `reds` cut, with a handed place unanswered: no gate debt. Route goes on; facts list `left open: handed, not answered`; G6.3 does not refuse. Reds' own open places keep their debt.
  - Zero reds: exit asks only the X1 empties of `reds` and `bugs`, the filter record and the handed answers.
  - Dead end: `stopped`, named (C4-1).
  
  5. STORY RECORD AND FILES
  - `findings` (story record). Written by `record.py add|revise` from the `product`, `tests`, `reds` and explore performers. Read by `exit_check.py` (X1, X4, G5), `context.py` (rows whole) and `docs_build.py facts`.
  - `nothing_beyond` (via `record.py empty`). Written by performers, read by X1 and the facts.
  - Red fields (`root_cause`, `tells_apart`, `bug`, `known_bug`). Written by the analyst at `reds`. Read by G5.1 and the facts.
  - `bugs` rows (`manifestations`, `duplicates`, `linked`, `around`). Written by the analyst. Read by G5.3 and G5.P.
  - `expectations` kinds. Written by `plan`; revised to `person_word` by `run_stage.py` on approval. Read by G3.1 and `tests`.
  - Requirement rows from `ask.py answer` (C4-3). Written by code.
  - `exits` rows for approved proposed tests with no expectation. Written by `run_stage.py`.
  - `cases` section. Written by the analyst through `record.py`.
  - `answers/` (comparison and night). Read only.
  - Project knowledge (`knowledge.yaml`): axis and flaky-policy entries, written by `knowledge.py add` (performer, with source `answer:` or `found:`), read by `knowledge.py applicable` and the `context.py` knowledge block. Factory `knowledge-keys.yaml` untouched.
  - Factory files named: `factory/craft/exploration.md`, `deep-look.md`, `stand.md`, `red-analysis.md`, `check-selection.md`, `bug.md`, `report.md`; data `perturbations.yaml`, `craft-pages.yaml`, `stages.yaml`, `record-schema.yaml`, `empty-outcomes.yaml`, `gate-rules.yaml`, `red-causes.yaml`, `reasons.yaml`, `launches.yaml`. Tools `record.py`, `exit_check.py`, `context.py`, `rows.py`, `docs_build.py`, `pages_check.py`, `run_stage.py`, `ask.py`, `knowledge.py`.
  - Tracker: read only (X5).
  
  6. NUMBERS
  - Gate rows: ceiling 50, carried by the `gate_rules` row of `forge/budgets.json`, raised from 45 (W-409JGZ). A26 adds none.
  - Explore launch: 600 s, 100000 tokens, 30 turns; `cap_warning` at 80 %, cut at 100 %. Carrier: A1's explore row in `launches.yaml` (A26 cites it; values are A1's).
  - `refusal_relaunch_max`: named in A26 (exit rules, K3, K12). No value and no carrier file are given in A26.
  - Reruns before `flaky`: default 3 (on `red-analysis`, slices:A15, and in the flaky `needs` words of `red-causes.yaml`). A project policy entry (`applies: reds`) replaces it.
  - Stage-2 caps: A1's `product` caps row. Values are not in A26.
  - Stage-2 wall and tokens: shown on the dashboard (C4-6). No value in A26.
  - Perturbation axes: four rows in `f/data/perturbations.yaml`.
  - Seeded: `red-grouping` has four tasks (K22). `deep-look` names the three MyBooks cart bugs (F116).
  - `bug_or_not` options: four for `beyond`, three for `proposed_tests`.
  - `outcome` enum: six words (`matched`, `asked`, `not_done`, `open`, `bug`, `handed`). `seen` enum: five words (`present`, `missing`, `unreachable`, `access`, `nature`). Both in `record-schema.yaml`.
  - Report and `--tried`: no length limit (W-353, decision 2).
  - Replaced, no cap left: 12 probes, 3 reproductions, 20 min; 40 places and 10 neighbours; `watch` 5, `gap_summary_max` 300, `scribe_line_max` 1500.
  
  7. CLASHES
  - A26 (F74 status, line 49): "F74 status: its stage-2 half withdrawn (the Lead ... the owner may cancel)". The same paragraph says the product look is the stage-2 performer's own work, and STAGE 2 (line 54) plus keys K29 to K33 give that look in full. The text does not say whether the stage-2 look stands.
  - A26 title: the brief says the card is merged from A4, A24 and A26. The file names A24 (line 199, "A24 (merged into A26 above"). Search `A4[^0-9]`, case-insensitive, positive control A24 matched: no A4 in the file. The A4 merge is not stated here.
  - A26 (line 50, 57, 71): cites "plan v1.10 F17", "plan spec-walk ruling А", "plan 1д p3-4" as authority. These are plan records outside this zone, used as sources of rulings.
  - Removed things: none seen. Search for "conductor", "waits for", "plan file", "night" (case-insensitive) found no conductor and no "waits for the night-mode card". Night appears only in the edges (line 67) and as a C4-3 pointer.
  
  Trail: Grep (content, -i, -n, -o) `A26|A4\b|A24`; Grep (-i, -o, -n) `conductor|waits for|plan file|night|A4[^0-9]|A24|A35|A3[^0-9]`; Read of /tmp/claude-0/s/375135407914/scratchpad/desc/brief.md; Read of /tmp/claude-0/s/375135407914/scratchpad/l151-clone/forge/specs/20261126-forge2-light-factory-spec-part6.md in full, lines 1-227.
  
  Not done: cards A28 (d), A33, A36, A1, A3, A21, A22, A23, A29, A35, C4-6, C4-7, C0-4 and the `ask.py` and `knowledge.py` tools are named in A26 but sit in other parts or other specs; their text was not checked. The G5.P stop name is not given in A26. Values of `refusal_relaunch_max` and the stage-2 caps were not found in the zone. Live state (whether any code, page or knowledge file exists in the factory) was not measured: this is only what the spec text says.


## t-9971HOU -- part 8

  Zone digest: part8 cards A28, A29, A30 (B16 skipped, as the brief says). File: /tmp/claude-0/s/375135407914/scratchpad/l151-clone/forge/specs/20261126-forge2-light-factory-spec-part8.md (lines 39-103, read whole in chunks).
  
  Size note: the brief asks for about 1500 words. CLAUDE.md caps a final message at 2,000 characters. This report is longer than that cap. The Lead should decide which rule holds.
  
  1. CARDS
  - A28 | Her answers move the work. The factory tries its own ways out first. A repeat question names what is still open. A breach with no test becomes a bug draft. | built as: data `questions.yaml` (critical causes table, dead_end form); tools `ask.py`, `run_stage.py`, `record.py` (`handed`), `exit_check.py` (G5.3), `context.py` (two lines); pages: questions page, `bug.md`, `exploration.md`, `manual-pass.md` (C2-5, C2-4); rule text: follow-up limit and identity in `ask.py`.
  - A29 | One launch per ready work. One lease per stand. A torn run leaves the stand "unknown" until someone resets it. | tools `run_stage.py` (claim, steps S1-S5), `stand.py` (lease, release, status, mark, reset), `run_tests.py` (torn mark); data `launches.yaml` column `stand`, knowledge key `stand`; pages `stand.md`, `check-selection.md` (C2-4, C2-3); seeded set `measure/seeded/stand/shared-resource/` (C2-6).
  - A30 | Story spend and full wall time are counted beside the context cap. Decision rows are never cut. A fix counts only on an identified build. Bars and three variants for the factory's own measurement. | tools `dashboard.py` (C4-6, the one counter), `docs_build.py facts` (C3-5), `exit_check.py` (G5.2, G6.2), forge hook `budget.py.next` (B5); report item "Cost" in `report.md` (C2-2); measuring runs C2-7, C2-8 (no test).
  
  2. FLOW (in order, as the zone tells)
  1. `next` writes a `claim` to the journal under the record lock, then launches the stage. It waits for the return (A29 (a)). Code acts.
  2. A stand launch takes a lease through `stand.py` in the same locked step. If the stand is busy, nothing starts and the stage waits (A29 (b)). Code acts.
  3. The stage's agent asks through `ask.py`. Blocking forms are `critical` and `dead_end`. Non-blocking ones are `beyond`, `proposed_tests`, `new_requirements` and they let work go on (A28 (a)).
  4. After her answer, the next `next` either makes a move for that target (`caused_by`) or finds an open follow-up. If neither, the asking stage's performer is relaunched once with her words verbatim. That performer classes them (A28 (a)).
  5. A breach with no test: the performer writes a `bugs` row with `no_test` and evidence (A28 (d)). A suspicion it cannot settle is handed to `reds` with `outcome: handed` (A28, HAND TO reds).
  6. `reds` reads the handed rows and the drafts. Drafts go to the bug-or-not stop, which she decides (A28 (d); A30 (b)).
  7. The report's facts list rows awaiting her decision whole. It shows the Cost line and any "Not proven" entries (A30 (a)-(c)).
  
  3. THE PERSON
  - `stand_busy` critical question (A29 (b)). Asked only after 1800 s of waiting (at 1801). Answers: "wait 30 minutes more" (waits again); "the holder is gone: release" (removes the holder, marks the stand unknown); "go on without the stand" (relaunch with no lease, block line); "stop". In comparison or night: stopped, named.
  - `stand_unknown` critical question, only when no reset command exists (A29 (c), S5 (iii)). Answers: "I have reset it"; "it is fine as it is" (her words, stand becomes known); "go on without the stand" (environment owner only); "stop".
  - Factory-cause critical question (A28 (b)). For `source_unreadable` she sees FR-50's three answers: not needed, here is how to reach it, here it is as text. For the other factory causes she gets "pass" (writes a `passes` row and a `factory_findings` row) or "stop". In comparison or night, "stop" only.
  - Product, person or environment critical questions are asked as before. A28 (b) keeps them outside this card.
  - `dead_end` question (A28 (a), (b); A29 (a)). Raised by code at the follow-up limit, a second cut, a second claim break, or a host launch error. Its text names what is unsettled and what was tried from the journal. Her answer, or `resume` with words, reopens the target.
  - Follow-up question (A28 (a)). First line reads `follows <root>: still open: <unsettled>`. She answers again.
  - Bug-or-not stop (A28 (d); A30 (b)). Each draft shows its repro steps, its source quote, its evidence form, and any `no test: <why>` or `not repeatable: <why>`. She decides. Her word may waive the stop through the `stops_waived` key (C3-6).
  - Test plan stop (A30 (d)). The `return` variant reads `fixes: <words>` from `answers/` at this stop.
  - `decide_later` is a legal answer. It moves nothing and goes to "Open questions" (A28 (a)).
  - Her doors are commands, not questions: `run_stage.py release --reason` (A29 (a)) and `stand.py release --reason` (A29 (b)).
  
  4. REFUSALS, CUTS, DEAD ENDS
  - `ask.py` refuses a third follow-up on an unchanged unsettled identity. Door: `refused: <root> followed up 2 times`, then the dead_end question (A28 (a), K4).
  - `ask.py` refuses `--follows` that names no answered question of the same identity, and a blank `--unsettled` (A28 (c)). It refuses nothing for `--tried` (A28 (b)).
  - Same identity already answered: nothing is asked. It prints `answered: <qid> ...; changed since: ...` and exits 0 (A28 (c)).
  - `record.py` refuses `handed` at any stage other than `product` or `tests` (A28 (2)).
  - A stand busy costs a print and a wait, never a refusal. Stages without the stand go on (A29 Free agent).
  - A stand lock busy after 10 s of retries prints `stand lock busy` and claims nothing (A29 LOCKS; C3-1).
  - A run on a stand of unknown state is never green (A29 (c)).
  - A second break of the same claim, or a second cut, gives `stopped` with the dead_end question (A29 (a); A28 (b)).
  - Case chain spent at its limit: no relaunch (A29 K17).
  - Comparison and night: follow-up limit, or a busy or unknown stand, stops the target and names it. Other groups go on (A28 (a); A29 project differs). No `passes` row exists, so factory causes offer "stop" only (A28 (b)).
  - Night: answers only by option id, never free words. No answer means open and the target stops (A28 edges).
  - Comparison: answers come from the `answers/` file (A28 edges; C0-4).
  
  5. STORY RECORD AND FILES
  - `record.yaml` (C3-1): rows `bugs` (`no_test`, `source_quote`), `findings` (`outcome`), `handed` (`why`), `decisions` (`by: <stage>`), `passes` (written by `ask.py`), `factory_findings`, `runs` and `evidence` (`proof`, `obtained_by`). Writers: `record.py` called by the stages (product, tests, reds, explore), and `run_stage.py` for `unprotected`. Readers: `exit_check.py`, `context.py`, `docs_build.py facts`.
  - `record.yaml.lock` (C3-1): taken by `run_stage.py` and `record.py`.
  - Journal (C4-6): events `claim`, `launch`, `claim_broken`, `stand_wait`, `stand_unknown`, `stand_takeover`, `stand_reset`, `test_run_start`, `test_run_end`, `stop_wait`. Written through `journal.py`, called by `run_stage.py`, `run_tests.py`, `stand.py`. Read by `dashboard.py`, `budget.py.next`, and the dead_end `tried` text.
  - `questions.yaml` (C4-3, A28): critical causes table and dead_end form. Written by the factory. Read by `ask.py`.
  - `ask.py` answer rows: written by `ask.py` from her answers. Read by `run_stage.py` for the answer move.
  - `stand-lease.json` and `stand-lease.lock` in the `lease_place` folder (A29 (b)): written only by `stand.py`. Read by `run_stage.py` (S4) and `stand.py status`.
  - `launches.yaml` column `stand` (A1, A29): read by `run_stage.py`.
  - Knowledge file keys (C3-6): `stand` (name, lease_place, sharing, reset, variants), `parallel_max`, `who_answers`, `stops_waived`. Set by her word or a found practice (A29, A28, A30 project differs). Read through `knowledge.load`.
  - `stages.yaml` column `craft_ref` (C3-2): read by `context.py`.
  - Craft pages: `bug.md`, `exploration.md`, `manual-pass.md` (C2-5, C2-4); `stand.md` (C2-4); `check-selection.md` (C2-3); `report.md` (C2-2). Written by the factory's authors, read by performers and critics.
  - `red-causes.yaml`, `gate-rules.yaml` (C3-3); `dashboard.yaml` (C4-6); `record-schema.yaml` (C3-1). Written by the factory, read by the gate and dashboard code.
  - `docs_build.py facts` output (C3-5): written by code, read by the critic and the person.
  - `P/scripts/stand_lease.py`: the old mechanism, kept (A29, OLD MECHANISM).
  
  6. NUMBERS
  - `follow_up_max` = 2 per root. Carrier: frame 8 data row (A28).
  - `claim_stale_s` = 7200 s. Carrier: frame 8 row (A29).
  - `stand_wait_s` = 1800 s. Carrier: frame 8 row (A29).
  - Launch wall cap = 1200 s. Carrier named in A29 (a) as A1's figure; not read here.
  - `record_lock_wait_s` = 10 s, retry 0.2 s, lock older than 60 s with a dead pid broken. Carrier: C3-1 (named in A29).
  - `case_returns_max` = 2. Named in A29 K17; no carrier named in the zone.
  - `parallel_max`: the stage row's value unless the project sets it. Carrier: key `parallel_max` (C3-6), stage row in `stages.yaml`.
  - `sharing`: `one` (default), `walks:<n>` (n a positive integer), or `free`. Carrier: knowledge key `stand` (A29).
  - Wall and token bars: "5x" wall and tokens. Carrier: C2-7 Acceptance (A30 (d)).
  - Spend: sum of four token fields. No cap, no warn line (A30 (a)).
  
  7. CLASHES
  - Near-clash, A30: "No warn line: the spend and time figures stay in the journal" (A30 (a)) beside "B5's warn line prints `spend`" (A30 K8). The first is the factory; the second is the forge hook. The words sit together and may read as contradicting each other.
  - A29 (c), options: "go on without the stand" is marked "(owner `environment` only ...)". The A29 header says `stand_unknown` is owned by "factory after a cut, else environment". The zone does not say which branch offers "go on" after a cut.
  - A28 (c): "`--follows` ... as (a) found its move" uses "(a)" for a sub-part of the same card. Ambiguous, minor.
  - A30 (d): "wall and tokens keep 5x (over 2x a finding)". The bar cannot be read clearly.
  - Pointers with no live record found: "spec walk A28", "spec walk A30" (A28, A30), and "(plan V3)" (A28 (a)). My search of `forge/` returned hits for "spec walk" under `forge/archive/` only, in the first 30 of 82 files. I did not check the rest.
  - `case_returns_max` and `record_lock_wait_s` (A29) name no carrier file in this zone.
  - Checked and not found: "conductor", "night-mode card", "plan file" (zone-wide, case-insensitive). Positive control: the same tool with the same flags found "night" 12 times in this file.
  - Pointers that exist: C4-9, C4-15, C4-7, C3-7, A35, A27, A25 (deferred; A25 exists in part5), B15, C0-3, C2-3, C2-4, C4-5, C4-8 are all present as headings.
  
  Not done
  - B16 skipped, per the brief.
  - Cards referenced but not read (A25, A26, A27, A35, C0-4, C0-5, C2-7 and others). I checked only that their headings exist.
  - The "sources and understanding" and "approve" stops are not described in this zone. I did not search elsewhere for them.
  - Option sets for the bug-or-not stop are not spelled out in this zone.
  - Live state of any file was not measured. I read the clone at 7425eb3 only.
  
  Trail
  - Read: /tmp/claude-0/s/375135407914/scratchpad/desc/brief.md; /tmp/claude-0/s/375135407914/scratchpad/l151-clone/forge/specs/20261126-forge2-light-factory-spec-part8.md (lines 39-103 in chunks).
  - Grep (content, part8): `^#+ .*(A28|A29|A30|B16)`; `(conductor|plan file|night-mode card|waits for the night)` with -i; `night` with -i (positive control).
  - Grep (files, forge/specs): `^#+ (A1|A3|A9|A14|A21|A26|A27|A35|C0-4|C0-5|C2-2|C2-5|C2-6|C2-7|C2-8|C3-1|C3-3|C3-5|C3-6|C3-7|C4-1|C4-2|C4-3|C4-4|C4-6|C4-7|C4-9|C4-15|B5)\b`; `^#+ (A25|C0-3|C2-3|C2-4|C4-8|B15|C4-5|B13)\b`.
  - Grep (count, forge/): `(case_returns_max|record_lock_wait_s|spec walk|plan V3)`.


## t-9972HOU -- part 10

  Zone: /tmp/claude-0/s/375135407914/scratchpad/l151-clone/forge/specs/20261126-forge2-light-factory-spec-part10.md (lines 1-309, whole). Spec text only; the factory is not built in the clone.
  
  Size note: the brief asks ~1500 words; CLAUDE.md sets a 2,000-character cap on final messages. I kept the digest whole (a truncated report does not count as delivered). The coordinator should settle the conflict.
  
  1. CARDS
  - A31 | Stage-1 craft: every sentence has a home, sources read by authorized routes, contradictions keep both quotes, an absence needs its control, one question holds both readings. | pages `requirements`, `questions`, `check-selection`, `red-analysis`; `stages.yaml` sets (`questions` added to plan, tests, reds); `f/tests/test_rows.py`; `questions` How checked regenerated (A21).
  - A32 | Check design: named techniques, observable Then, defect hypothesis per check, search before adding, lowest level. | pages `check-selection`, `levels`, `automate`, `regression`, `test-code`, new `test-case`; `findings` with `deviation:`, `assumptions` with `precondition:` (no new field).
  - A33 | Test, run and red craft: walk as a user, test code that holds, no reason reads as a pass, red before the change, stand judged apart from product. | pages `manual-pass`, `stand`, `test-code`, `red-analysis`; `reasons.yaml` gains `field absent from the response` and `step impossible in the product`; `docs_build.py` Not proven list; tests `test_exit_check.py`, `test_docs_build.py`.
  - A34 | Critic craft: empty lists are challenged, unlooked-at items go in a note, a red at its own check spares the probe, round limits. | `common` entry in `craft-pages.yaml`; `critic_findings` note in state `to_report` (opens no round); probe method `observed_red` in `record-schema.yaml`, counted by G4.5; report Not critiqued list.
  - A35 | Bug, report and frame: the record is the handoff, one launcher owns stage transitions, replayable bugs, severity and duplicates, left items whole, personal data masked, dearest stage. | pages `bug`, `report`, `stand`, `test-code`, `manual-pass`; `bugs.severity` and `severity_reason` (any words, never refused); view `dearest_stage` in `dashboard.py` and `dashboard.yaml`; `launches.yaml`; `host_adapter.py`; `evidence.py` printed text.
  - A37 | Requirements completeness (below). | page `requirements`; `record-schema.yaml`; new `source-outcomes.yaml`; `sources` fields; `exit_check.py` G1.1 `fields_present`; `context.py` late-source line; `docs_build.py` understanding and test-plan facts.
  
  What A37 does: every item found becomes one `sources` row with one outcome. Words come from `source-outcomes.yaml`: read, partial, unavailable, asked, not_relevant, unclear, left_out_by_person (A37 L1, L7). Comments and attachments are read whole; a summary or truncated route is `partial` and another route must be tried (L2-L4). A 404 is `asked`, never "unreachable" (L5). Each read source keeps a saved copy (L7). A standing instruction is a step with an X7 row (L9). A source found late gets a row at that later stage (edge). Measurement M (seeded, three requirements, `--repeat 2`) decides whether A31 L17 stays (A37 L10).
  Where the person meets it: at G1.P she sees every source row with outcome words, first in the `sources_check` message, then in the understanding's Sources item (A37 Delivers). A 404 question waits in that same stop (L5). Her skip list is given before the run and checked at G1.P (L8). Found-late rows appear in the Found late section of the next test-plan or report (L12).
  
  2. FLOW (stage names as the zone uses them)
  1. sources: `requirements`; G1.1 checks rows at exit; G1.P is the person's check.
  2. plan: `check-selection`, `levels`, `regression`; G3 critic; G3.P is the test-plan stop.
  3. product: `stand` read.
  4. tests: `test-code`, `manual-pass`, `automate`, `stand`; G4 critic; G4.5 probe rule. `test-case` runs at stage 4, per group, after G3.P: supplied cases first, then one case per check (A32 L24).
  5. reds: `red-analysis`, `bug`; closed causes in `red-causes.yaml`; G5.P is the bug-or-not stop.
  6. report: `report` page with facts from `docs_build.py`; G6 critic; G6.P before anything goes out.
  Code moves it: `run_stage.py` owns stage and critic transitions (A35 L6), `record.py` writes rows, `exit_check.py` checks gates, `critic.py` runs critics.
  
  3. THE PERSON
  - G1.P (stop: sources and understanding): source rows with outcome words (A37 Delivers). Answers to a 404: access given (row revised and read) or none (`unavailable` with attempts) (A37 L5, edge).
  - Requirement text changed while waiting (stop: critical question): new text, old text as a known gap, or stop; never waived (A37 edge, L6).
  - G3.P (stop: test plan): reads the plan (A35 L2). The zone names no answer options here.
  - G5.P (stop: bug or not): confirms the bug as a tool-written answer id; a possible duplicate is decided here (A35 L10). A red is `reproduced` by a linked red test or `no red test: <why>` (A35 L13).
  - G6.P (stop: before an outward write): report, MR, and any branch switch. A branch switch needs her word as a `permissions` row, `action: branch_switch` (A35 Delivers). Left-to-you items appear in the report (A35 L15).
  - Non-blocking questions (A31 L20): written at once, work goes on, what rests on them is marked; options carry cost (C4-3). Her own words about what she called a bug are the expectation (A31 L18).
  - A blocker that changes goal, boundary or expected behaviour is a `critical` question under Blocking questions (A31 L4).
  - Severity is never asked and never required at any exit (A35 Delivers, K4).
  
  4. REFUSALS, CUTS, DEAD ENDS
  - `record.py` refuses an unknown `source_outcome`, naming the file and door (A37 K8). It refuses `step impossible` without a question id, and `field absent` without a shape source or question id (A33 edges). It accepts `saved_copy: none -- holds a secret`, never resolved as a path (A37 edge).
  - Enum refusals only; free words pass: `severity`, `other: <words>` (A35 K4; A33 L18).
  - A deviation or a norm contradicting testing logic is never refused; it becomes a question with its reason (A32 edge).
  - Fix rounds: `fix_rounds_max` = 2 (A34 L12). A stuck challenge goes to `to_report`. Environment or tooling faults spend no further round (A34 L9).
  - Case returns: after `case_returns_max` author launches (C4-1) a defect is no longer returned; the case is automated as written and both sides go to the G4 critic (A32 L6).
  - Dead ends: `stand unavailable` names owner and remedy (A33 L21). `inconclusive` after two failures with nothing in the way goes to `reds` (A33 L20). `not_reached` and summary `unknown` are never a pass (A33 L15).
  - Comparison and night (A37 edge): at a route stop, comparison takes the launching model's answer from `answers/`; night takes an option id only, never the person's word. In both, a dead end asks nothing, the target is stopped and named, and the report names every stop and dead end. In both, no branch permission is asked; the tree is left as is and named (A35 edge).
  - No cut rule in this zone. The dashboard prints `unmeasured: <stages>` with no maximum (A35 K7).
  
  5. STORY RECORD AND FILES
  - `sources` rows (fields in A37 L7): written by the sources stage via `record.py`; late rows by any stage with the optional leave (A37 K9); read by G1.1, G1.P, understanding, Found late.
  - `questions` section: written by stages meeting two readings (A31 L18-L20); read by the person (C4-3) and later stages.
  - `findings` rows: critics and stages; `about` a check or case; `returns: case` with `case defect:`, or `case kept:` (A32 L6, A33 L6).
  - `assumptions` rows with `precondition:` (A32 K5): written at `tests`, read by the `tests` context.
  - `critic_findings` in `to_report`: critics; read by the report's Not critiqued list (A34 L3).
  - `probes` rows, `method: observed_red` (A34 L10): critic; counted by G4.5.
  - `cases` rows (`checks`, `path`, `form`, `place`): the test-case author; read by the automator.
  - `bugs` rows: written by `reds`; read by G5.P and the report.
  - `permissions` row (`branch_switch`) and `factory_findings` `left_incomplete` (A35 L15): read at G6.P.
  - Project knowledge: entries with `applies:` (`sources`, `stand`, `levels`; A31 L8, A32 L20); key `stand` holds accounts, person-only (A33 L3).
  - Factory files: `source-outcomes.yaml` (new), `reasons.yaml`, `red-causes.yaml`, `craft-pages.yaml`, `stages.yaml`, `record-schema.yaml`, `gate-rules.yaml`, `launches.yaml`, `dashboard.yaml`, and the tools named in part10 section 6.
  
  6. NUMBERS (value, carrier)
  - Gate-rule ceiling 50: `forge/budgets.json` (section 1).
  - `fix_rounds_max` = 2: A13 (cited in A34 L12).
  - `case_returns_max`: C4-1. Value not in this zone.
  - `stage_start_load`: C1-2; "not set" in phase 1 (A31 E2).
  - Seeded set R1-R16 and measurement M (three requirements, `seeded.py run --repeat 2`): A37 seeded rows.
  - Source rows: no limit (A37 edge, W-353).
  - Severity default words: four, in the `bug` page's bugs example (A35).
  - Probes: one probe, one run (A34 L7).
  
  7. CLASHES
  - A31 edge: "at `reds`, whose leaves hold no `questions` section" vs A31 Delivers and K5, which put `questions` in reds after the set change. The edge may describe the state before the change.
  - A37 K4: "the `requirements` set holds R1-R16 and M" uses seeded-row names for set rows; R1-R16 are seeded traps under measure/seeded.
  - Pointers outside the zone, not checked: C4-15 (A37 L7), C4-9 (A35 amended-by), C4-8, C3-7, C2-7, C1-2, B13, B15, C0-1, C0-4.
  - Searched for "conductor", "waits for the night", "plan file": none seen in part10.
  
  Trail
  - Read: `/tmp/claude-0/s/375135407914/scratchpad/desc/brief.md`; `/tmp/claude-0/s/375135407914/scratchpad/l151-clone/forge/specs/20261126-forge2-light-factory-spec-part10.md` (lines 1-309).
  - Grep `^#|^##` on part10; Grep `night|conductor|plan file|waits for|stage 2|G1\.P|G3\.P|G5\.P|G6\.P|critical` on part10; Grep `night|conductor|waits for the night|plan file|C4-15|C4-9|C3-7|C4-8|C2-7|X7|source-outcomes|sources_check` on the specs folder (count: 758 matches in 80 files); Grep `C4-15|C4-9|C3-7|C4-8` on the specs folder (files: 52).
  
  Not done
  - Pointer targets outside part10 (C4-15, C4-9, C4-8, C3-7, C2-7, C1-2, B13, B15, C0-1, C0-4) were not opened; this zone does not define them.
  - The craft pages, data and tools named by the cards are not built in the clone, so "built as" lines are spec intent only.
  - Carry tables (A31-A35 and the A37 P/I table) were not digested row by row, per the brief. Their purpose: each maps old role-file rules to a craft page; sections 1-5 name the pages they feed.
  - Values of `case_returns_max` and `stage_start_load` are not in this zone.
  - G3.P answer options are not named in this zone.
