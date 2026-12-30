# Critic r1: plan "дашборд старой фабрики в лёгкой фабрике" v4 (L-440AMX; t-10250AMX)

Judged by the idea-goal plan bar, not the spec bar. Owner answers W-558AMX..W-562AMX taken as given. Base d323751 (origin/main: no -- 16 ahead, 0 behind; the carriers read are identical on both).

## Verdict lines

- plan v4: blocker -- three blocking findings (B1 a premise that does not reproduce, B2 a money model that prices a measured session wrong, B3 a P18 check with one source); all are text fixes the Lead can apply, none changes the architecture. failure_class: recon.
- success lines (DoD 1): fit_with_fixes -- 1, 5, 8, 9 measurable as written; 2, 4, 6, 7 need N5; 3 needs B3.
- facts (DoD 2): fit_with_fixes -- nine rows reproduced (Spot-checks); the ignore-file premise does not (B1).
- rules and principles (DoD 3): blocker -- P18 named, not kept by success 3 (B3); frame F7 carriers not named (N1).
- decided-myself items (DoD 4): fit_with_fixes -- serve mode N6; rate list B2, N3; estimate N8.
- seam 1a/1b (DoD 5): fit_with_fixes -- named only as "which journal lines"; not yet enough to rule (N2).
- intersections and siblings (DoD 6): fit_with_fixes -- N3, N4.
- one road: fit_with_fixes -- page language (N7) and the forge/factory transcript-reader pair (N3a); fixes in this round.
- factory node (`project differs:` / `free agent:`): fit_with_fixes -- answered in substance by the axis lines and the free-request scope; specs 1a and 1b carry both lines (currency, label language, page place, ticket form).
- VARIETY: fit -- unknown usage form, rate, harness, ticket each have a named state ("не измерено", "тариф неизвестен", own number); none blocks, defaults to 0 or goes to the person.
- duplication and consistency: blocker -- the rate list and pricing ignore the forge's existing rate table and pricer (B2, N3b).
- class completeness: money place (page, snapshot, collect, story report, `--out`, project rate correction, rate list); money value (token kinds, tiers, speed, server tools); readers (factory transcript reader, forge L-30, L-437PKP, `price.py --run`); C4-5 profile (C4-13 probe, specs in flight).
- probe: none -- plan gate, no code.

## Findings

**B1 (blocking) -- the work folder is not ignored by the project's git.** The plan (Нестыковки, W-561AMX line) says install writes the factory folders into the project's `.gitignore`, "так говорит спека". The spec does not say it: part3b C4-14 Delivers 8 IGNORE FILE creates `<work_root>/.gitignore` on a first install only, holding `/factory/`, `/factory.*/`, `/install.json*`, "never edited or re-created"; K14: `replaced` with no ignore file -> `ignore: absent`. So `<work_root>/stories/`, any dashboard place and `.light-factory/knowledge.yaml` are not ignored. Failure: default install, a manual pass builds the page under `.light-factory/`; `git status` prints it as `??` (success 7 fails); an agent staging with `git add -A` for its MR commits money -- the factory itself puts money in the repository (W-561AMX; P18 "Money is never written into repository files"). Same class: the project's rate correction, if kept in knowledge, sits in a tracked-by-default file and fails success 7's tariff grep.
Fix: correct the fact row (carrier C4-14 Delivers 8: three rows, stories not covered); "Что меняется" says the page, its snapshot and the project's rate correction live in one place the ignore rows cover, C4-14 gains that row, and 1b says what an existing install gets. The ignore row is a default placement, not the code guard W-562AMX declined (the user can still add the page); if the Lead reads it as that guard, it is a question to the owner. Recommended: the ignore row.

**B2 (blocking) -- "the same four token kinds" (World practice, OpenTelemetry row) prices real sessions wrong.** Measured now on the Architect's transcript `5c534ac3-...jsonl`, 93 requests deduplicated: cache writes 5m 0, 1h [private]; every usage record carries `ephemeral_5m/1h_input_tokens`, `speed`, `server_tool_use.web_search_requests`. The forge's `measure/rates.yaml` (one writer `price.py add-rate`) prices `cache_write` as 5-minute ONLY with `cache_write_1h` apart (Opus 5.5: 5 vs 8 per million), plus `speed` and `prompt_over` tiers (Haiku 5.5 split at 100,000 prompt tokens); the old `model-rates.json` also splits 5m/1h. With four kinds this session's cache writes price 37.5% low, shown as exact (P18: "one wrong figure is never shown as exact"); success 7's "tokens of its row × the named rate" cannot hold for a row crossing a tier.
Fix: rate rows take the form of `measure/rates.yaml` (5m and 1h writes, speed, prompt tiers); each request is priced by its own row and a row sums its requests; a usage element with no rate (a server-tool charge, an unknown speed) makes the sum "неполная", never 0. Success 7: hand recount on one request per table, then row = sum of its requests.

**B3 (blocking) -- success 3 is not P18's check.** P18 and frame section 1 ask for "equality of two independent sources" and a price equal to "the sum of the spend per agent". Success 3 compares the page with "the sum by its transcript, counted by a separate command" -- the same bytes: through the one reader the difference is 0 by construction; through a second reader it is a second road.
Fix: (a) per ticket: stage rows + request rows + "без тикета" = per-agent sum (main chain + children) = session total, both shown (the old `reconciliation`); (b) for a code launch the transcript sum equals the usage the harness returned for that launch (C4-6 journal `tokens` from the result output) -- the independent source; disagreement shows `от .. до ..` with a finding (frame P18); no harness figure -> "вторая сумма: не измерено".

**N1 -- F7 carriers not named.** "Правило о деньгах не меняется", yet these change in letter: frame section 1 P18 ("files in a project carry tokens and time, money only at display (F7)"); part2 Common ("no money figure in a factory file (F7)"); part3 gap line ("no file allowed to hold a rate"); C4-6 K3 and test ("money absent from files"); forge/FACTORY.md decision 3 ("цену дашборд показывает только на экране, если ему дали тарифы"). Fix: one line in "Что затронуто": the page in the ignored work folder is display (W-560AMX, W-561AMX), the shipped list is the package's one rate file; 1b amends the five carriers.

**N2 -- seam 1a/1b, to rule before the parallel dispatch.** (S1) kinds 1a writes: free start, path end, refile; exit-check and launch lines stay their owners'. (S2) fields: ticket, UTC time, session identity -- the session id where the profile names it, else a unique id the command prints (the fallback search needs it, W-546PKP); a join by time alone across two parallel sessions is B-195's class. (S3) which journal holds a free request's lines for a `LOCAL-<n>` or refiled ticket (no copies, D-69AMX). (S4) "одной перезаписываемой строкой" means an appended line, last wins (2f is append-only, one writer); the word reads as an in-place rewrite. (S5) the ticket attribute is a measurement no gate reads (D-41).

**N3 -- siblings of one road.** (a) L-437PKP is a forge check (Python, D-40) that "Reuses the cost spec's transcript reader (L-430PKP)" and "Waits: the cost spec r2 accepted" -- r2 is stopped, and a forge check cannot take 1b's Go reader; its road is L-30's survivor (`forge/hooks/budget.py`, `forge/tools/band.py`). Fix: the sibling line says factory and forge readers are two parts by D-40; the Lead rewrites L-437PKP's text and wait onto L-30. (b) `measure/tools/price.py::compute` (five kinds, speed, tiers, `mixed:` refusal, harness figure, range) and `measure/rates.yaml` exist. Fix: the shipped list is written from `measure/rates.yaml` at a release by the forge, which keeps it current -- name who and when. (c) `price.py --run` prices comparison runs from journal `tokens`; a free request has no launch row, so C4-7's free-path arm has no carrier. Fix: 1b names how C4-7 gets per-request usage with no third reader (e.g. a no-money export).

**N4 -- intersections.** Missing: specs in flight editing C4-5, where 1b adds profile rows -- `20261212-launch-text-form-spec.md`, `20261212-free-path-card-edits-spec.md` (entry_place), `20261212-page-specs-lead-rulings.md` (m4-m6); C4-13 (each new row is a probe point for an assembled profile, axis 8); C4-14 (B1). The retracted "48 metrics not carried" stands in `forge/specs/20261125-forge2-light-factory-spec-part2b.md` and `factory/data/craft-pages.yaml` (both refs:A34); name them.

**N5 -- success lines.** 2: name the run (success 1's task, agent-led) and say a stage with no exit check shows as one joined span, named, never split by guess. 4: the bound compares with "около 1,1 КБ (оценка, не проверено)"; give an absolute byte bound or measure r2's text now. 6: "growing numbers" does not test "up to the last finished request"; add: at each build the page sum equals the separate count taken then. 7: a currency-sign grep over all tracked project files cannot give 0 where the code has `${...}` or `$VAR`; grep what the pass changed (`git status --porcelain`, `git diff` against before).

**N6 -- serve mode (DoD 4a).** Weighed: the only road to success 6 and 8 without hooks, small in Go's standard library, keeps W-559AMX. Missing: (i) a browser on another machine than the work folder (cloud or SSH session) cannot reach the port; success 8 names what the page says there. (ii) Rule 13: outside input unnamed -- requests to the port (any local page can call it), the transcript (tool output carries ticket and product text and can echo the printed marker), the project's rate correction. One line; the cases are 1b's.

**N7 -- page language.** Axis 10 says labels follow the language key; "Решила сама" defers it, so either the labels are package text (axis untouched) or the key applies. Recommended: labels as data rows read through the existing key `doc_language` from v1, English rows only, another language falls back to English and says so.

**N8 -- the 2,500-line estimate (DoD 4c).** Kept as a labelled estimate with the COORDINATOR tripwire (twice the estimate goes to the owner). It compares across metrics: 7,994 lines are two whole files (three tabs, estimates, Codex, external consumers, incremental capture, locks), not phase 1, leave out 1,888 lines of helper modules, and the tripwire counts nonblank lines. Fix: state both scopes; per-node estimates go in dispatches.

Minor: "в конце стори" has no subject (which code; the agent-led path has no closing code) -- hard rule 1. The HTML row says "в новых карточках" but greps the frame and FACTORY.md; part3b has 2 HTML hits, neither a dashboard.

## Readers

- forge/FACTORY.md: changes -- decision 3 (N1); the "По агентам" row keeps its C4-6 link, its text changes in stream 1b.
- forge/worklist-rows.yaml: unchanged -- "дашборд прогонов" and the part3b source stay true.
- forge/tests/test_score.py, measure/tools/price.py: unchanged while 2f launch `tokens` stay; 1b keeps them (N3c).
- forge/tests/test_budgets.py, forge/tools/size_ratchet.py: unchanged; each new `dashboard.yaml` view raises the view count, named in 1b's commit.
- factory/data/craft-pages.yaml: refs:A33 unchanged; refs:A34 changes (N4).
- forge/COORDINATOR.md, .claude/agents/builder.md: unchanged; the mechanism row per dashboard view and the estimate rule apply to 1b, 1в.
- usage_stream: archive only, n/a. Blind spots: transitive `price.py --run` (N3c); pinned value "48 metrics", 2 hits (N4); stale base answered above.

## Spot-checks

- Old repo @8310d66: catalogue grep 48 (control `"id"` 48); `wc -l` 3823 + 4171; `cost_capture.py` header "every API call is attributed to the task of the last marker before it", `task_at`, `sticky_activity_binding`: holds.
- Frame html 0 / dashboard 8; FACTORY.md 0 / 1; part3b 2 / 10: holds.
- Notes: 35 of 35, 8 ms, 361 then 488: holds; growth re-measured: 999 lines now.
- Scout tallies 9/23/9, 2/13/9, Cost 7 partial + top tools none: holds.
- Ignore-file premise: does not hold (B1).
- Duplicate request records: 74 of 101 repeated, 0 differ in `output_tokens` -- no finding.

## Trail

Read: the plan; idea-goal SKILL.md; D-69AMX answer; both scout files; notes.md; siblings.md; RULES.md (Measurement and money, Text shown, Universality, One action); PRINCIPLES P18, P22; frame section 1, 2f; part3b C4-6, C4-14; part3 F7 gap line; owner-words.yaml records W-557AMX..W-562AMX, W-541..546PKP, W-552PKP, W-235, W-241, D-40, D-41, W-419HOU; worklist L-437PKP, L-30, L-339JGZ, L-380JGZ, L-10, L-379JGZ, L-440AMX; measure/rates.yaml; price.py defs; old `model-rates.json`.
Commands: the counts above; `grep -i gitignore` over the frame parts and FACTORY.md; `grep -i '48 (metric|метрик)'` over forge, factory (2 hits; control: the plan, 4); Python reads of the transcript (usage keys, 5m/1h sums, duplicates); `git rev-list --left-right --count origin/main...HEAD` -> 0 16.
