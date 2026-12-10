Scout digest t-10046PKP, saved verbatim by the Lead.

RECON t-10046PKP (repo: /home/user/Forge2-for-QAFactory; spec paths in the spec's `owns:` say C:/QAFactory/forge2-repo/, which is not this checkout; the mapping is by name)

WORKLIST (read by Grep/Python-less parse, state field read directly)
- L-248JGZ: state open, for lead, kind build. text: "Подготовить мерный проект MyBooks".
- L-249JGZ: open, build. text: "Подготовить мерный проект ao3-wrapper".
- L-250JGZ: open, build. text: "Подготовить запуск и оценку сравнения".
- L-251JGZ: open, build. text: "Снять базовую линию свободного агента".
- L-6: in_work, topic measure. text: "measure/rates.yaml ships with no rate rows ... arm.py collect ... is not built". Premise stale: rates.yaml has 6 rows; arm.py has `collect` (main line 538, def line 496).
- L-178JGZ: open, topic stages, HP-1c: C0-4 prepare copies hosts/, host-probe.json, registration; refuses an arm with nothing copied; no_move cause host_launch -> unscored. Waits for HP-1a apply.
- L-155: open, critic-raised, Part 2 of pre-start gaps: both-orders rule of C2-7 for role exam; held for owner word W-375.

SPEC CARDS
- C0-1 (part1 table line 217; part2 deps only): place: plan + spec copies, README; owns README.md, forge/specs/. Present: README.md, forge/specs/SOURCES.md (source commit 58335c0, not C0-1 checked further).
- C0-2 MyBooks (forge/specs/20261125-forge2-light-factory-spec-part2.md section 2, lines 17-26): owns measure/mybooks/. Delivers byte copies (sha256 in measure/mybooks/SOURCES.md): truth.yaml (from experiments/mybooks/truth/add-to-cart.yaml, version v2026-11-05-owner, 24 cards), story/LOCAL-1.md, task/XPANBFLFA-44.xml (location "estimate"), free-prompt.md, stand/stand.ps1, stand/free-mcp.json, history/lr2-1-judgment.yaml, answers/README.md + named product answers; project.yaml (source, commit, copies_root, stand, env, model, allowed_tools, forbidden_hosts, machine_notes). Freeze by Lead acceptance commit. Keys K1-K5; test none (witness: sha256 table, score.py loads truth.yaml).
- C0-3 ao3-wrapper (part2 lines 28-37; part1 line 219): owns measure/ao3-wrapper/. truth.yaml schema truth/1, version v2026-11-25-hand; card = source, class, confirmed; freeze after owner confirmation of disputed cards (K4 person step); project.yaml source C:/QAFactory/ao3-wrapper read-only, stand.precheck_expect "real site: NOT reachable", forbidden_hosts archiveofourown.org.
- C0-4 launcher and scorer (part2 lines 39-49; part1 line 220): owns measure/tools/arm.py, measure/tools/score.py, forge/tests/test_score.py. Delivers arm.py prepare, launch, answer, collect; score.py cells, table, passes, compare; B4 price in run row; HP-1c factory-arm copy (L-178JGZ). Amendment draft forge/specs/20261201-c04-collect-draft.md (N1 collect; "no dispatch uses it before acceptance"; acceptance not checked).
- C0-5 free baseline (part2 lines 51-57; part1 line 221): owns measure/runs/baseline/. Two free runs per project = four runs, mode comparison, operator answers from answers/, judged by fresh critic against truth.yaml; result.md with spread, repeatability, price per run. Deps C0-4; K1-K4.
- Also cited: F5, F6, F7, F15, F21, F124(a), F170(a), B4, B12, B13, S11-1, P8, P13, P20, FR-59 (part2 section 2).

WHAT EXISTS (measure/, Glob `**/*` and `*`, positive control: same glob returns measure/tools/*.py)
- measure/rates.yaml (Read): 6 rows, all tariff_date 2026-12-01, sources are a pricing web page "the page shows no date": claude-fable-5-2, claude-fable-5-1, claude-opus-5-5, claude-sonnet-5-5, claude-haiku-5-5 (default), claude-haiku-5-5 (prompt_over 100000).
- measure/tools/arm.py (C0-4 partial, card line S11-1): subcommands `launch --task --spec --out [--dry-run]` (line 530), `compare a b [--allow]` (534), `collect --spec --out` (538). Functions incl. collect_row (479), collect (496). TRACE constant line 43 = "unchecked: no prepare record". No prepare, answer, score, --seed, mode-at-init. launch spec format is the role-seeded one (measure/seeded/arms.yaml).
- measure/tools/price.py (B4/B12): subcommands `check --base`, `add-rate` (model, currency, tariff-date, source, in, out, cache-read, cache-write, cache-write-1h, basis, speed, prompt-over), `--run <folder> [--at D]` (run report). Functions compute, bucket, add_rate.
- measure/tools/seeded.py (S11-1, role-seeded sets; amends C2-6): subcommands run (--set, --arm, --model, --role, --repeat), score (--set, --date, --table, --rule), judge (--task, --answer), due, live (--root). Not the C0-4 score.py.
- measure/tools/chat_gateway.py: subcommands serve (--port, --upstream, --key-env, --log, --session-header, --timeout, --idle-exit), ready (--port, --wait), stop (--port). Not named by C0-2..C0-5 bodies; its spec was not read.
- measure/seeded/ (role task folders, arms.yaml, sets.yaml, EXAMS.md): role-exam data, not MyBooks/ao3.
- measure/runs/: 20261208-* and 20261209-* probes and size results, forge-roles/ exams. No runs/baseline.
- Data rows: no truth.yaml, judgment, answers, story, stand, project.yaml, SOURCES.md for either project. Negative search: Glob `**/{LOCAL-1.md,XPANBFLFA*,no-decision-yet.md,free-prompt.md,free-agent-prompt.md,SOURCES.md,truth.yaml,judgment.yaml,RUN-INSTRUCTIONS.md,project.yaml,rates.yaml,score.py,prepare.py,answer.py}` returns only forge/specs/SOURCES.md and measure/rates.yaml (positive: rates.yaml matched). Grep `host_launch|hosts/|host-probe|prepare` in measure/tools: only the TRACE line (positive: it matched).
- Folders: measure/mybooks, measure/ao3-wrapper, measure/runs/baseline: Read returns "File does not exist" (positive control: Read of existing measure/seeded returns EISDIR).
- forge/tests/test_score.py exists but is the B4 price table (header `# card: B4`, imports arm and price; tests test_two_sources, test_per_model_and_at, test_bucket, test_run_row_refusals). No score.py test. forge/tests/test_seeded.py, test_chat_gateway.py also exist.
- measure/mybooks/SOURCES.md is cited in forge/archive/pass3-drafts/20261209-fold4-H1-draft.md only (archived draft).

PER RECORD
- L-248JGZ (C0-2, plus C0-4 scorer inputs, C0-5): missing: all of measure/mybooks/. Outside the repo: experiments/mybooks/* (spec part2 line 1 defines experiments = C:/QAFactory/forge-repo/experiments/): truth/add-to-cart.yaml, factory-vs-free-agent/story/LOCAL-1.md, RUN-INSTRUCTIONS.md, free-agent-prompt.md, stand/stand.ps1; ticket XPANBFLFA-44.xml (spec: "location `estimate`"); MyBooks source clones (C0-2 "pristine clones, read only"). Needs a running stand: C0-2 "stand" and C0-5 "stand reset/seed before each".
- L-249JGZ (C0-3): missing: all of measure/ao3-wrapper/, truth/1 file v2026-11-25-hand, owner confirmation of disputed cards (C0-3 K4, "person step"). Outside: C:/QAFactory/ao3-wrapper (spec: "source: C:/QAFactory/ao3-wrapper (read only)"); experiments/ao3-wrapper/factory-vs-free-agent/factory-vs-free-agent.md (truth sources); stand, precheck "real site: NOT reachable" (C0-3 line 32).
- L-250JGZ (C0-4): exists: arm.py launch, compare, collect (collect builds a row from run.json, raw.txt, price.compute, but writes collected.json into the out folder, not a run folder; TRACE always unchecked). Missing: arm.py prepare (clone, precheck, dry-run, dirty-source refusal, --seed fold), answer, score.py (cells, passes, table, compare), project.yaml, judgment/2 reader, mode set at record.py init (C3-1; no record.py in repo), HP-1c host copy and host_launch refusal (L-178JGZ). Test file for score missing. Outside: the harness (a claude CLI run) and stands; factory-arm needs `factory install` (C4-14) and host_adapter, not present in the repo; price needs tariff rows (provider list prices, not verified here).
- L-251JGZ (C0-5): missing: measure/runs/baseline/ (absent), four runs, judgment files, operator answers. Blocked by freezes of C0-2/C0-3 and C0-4 (spec part2 C0-5 deps). Outside: harness/API runs (money; rates.yaml rows carry list-price sources), stands, fresh-context critic judgments, owner's answers.
- L-6: premise stale as above; rate rows present; collect built; prepare absent. Outside: price row source is the public pricing page (rates.yaml line 6-11), no owner-side file.
- L-178JGZ: missing in arm.py: any hosts/, host-probe.json or registration copy; no refusal for nothing copied; no host_launch handling. Waits for HP-1a per record text.
- L-155: spec C2-7 in forge/specs/20261125-forge2-light-factory-spec-part2b.md lines 96-110 (both orders). No code path in measure/tools for both orders in the exam (seeded.py judge/run not checked for it). Held by owner word W-375 (record text).

OUTSIDE THIS REPOSITORY (quoted lines)
- part2 line 1: "`experiments/` (= `C:/QAFactory/forge-repo/experiments/`)".
- part2 C0-2 line: "`source` (pristine clones, read only, `stand.ps1`)".
- part2 C0-3 line 32: "`source: C:/QAFactory/ao3-wrapper` (read only), `stand.precheck_expect: "real site: NOT reachable"`".
- part2 line 13: "a measuring copy is never the owner's folder; nothing loads archiveofourown.org".
- forge/FACTORY.md line 322 (money): "в наших сравнительных прогонах цена ... записывается в файлы замера (`measure/`) с датой тарифа" (price is written to measure/ with tariff date).

Trail
- Read: forge/specs/20261125-forge2-light-factory-spec-part2.md (1-70), spec.md (214-225, 274-279), 20261201-c04-collect-draft.md (1-90), measure/rates.yaml, measure/tools/arm.py (1-22, 476-550), price.py (326-365), seeded.py (1714-1741), forge/specs/SOURCES.md (1-6), FACTORY.md (316-325), measure/seeded (dir check), measure/mybooks, measure/ao3-wrapper, measure/runs/baseline (dir check), factory (dir check).
- Grep: worklist.yaml with ids L-248JGZ..L-251JGZ, L-6, L-178JGZ, L-155 (-o windows); C0-1..C0-5 in spec files; "amends|revised by" with C0-; main/add_parser in measure/tools; MyBooks/ao3 tokens over repo (excluding archive, logs, runs); host_launch|hosts/|host-probe|prepare in measure/tools; test_score header; C2-7 in part2b.
- Glob: measure/* ; measure/tools/**/* ; measure/seeded/**/* ; **/{arm,price}*.py (positive); **/test_{arm,price,score,seeded}*.py; **/{truth,answers,stand,seeds,judgment} in measure; file-name set above; {README.md,forge/BOOT.md,forge/COORDINATOR.md} (positive).
- Bash was not available to this role; worklist parsed by Grep windows, not json.load.

Not done
- Bash/python not available: worklist records read via Grep windows; history tails (last notes) not read; states verified for the 7 ids only.
- Spec part3, part4b-*, part6-10, part2b cards C2-x and the HP-1 draft (commit 6b4566fad350) not read beyond the grep hits; amendments to C0-x found only in the c04 draft.
- forge/BOOT.md and forge/COORDINATOR.md not read (BOOT names the factory design rule for test-factory work).
- chat_gateway.py, seeded.py bodies, test_seeded.py, forge/tools/refs.py not read beyond the subcommand grep.
- Outside-repo paths (experiments/, C:/QAFactory/*) not reachable; their contents are not verified.
- No live-state check (stand, harness, money) possible with these tools; environment check is outside this role's tools -- a tier with Bash is needed.
