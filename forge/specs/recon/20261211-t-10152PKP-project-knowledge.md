# Recon t-10152PKP: project knowledge, its lifecycle and project areas (verbatim scout digest)

Dispatched by the Lead for plan L-415PKP (forge/specs/20261211-stage-task-and-pages-plan.md). Saved verbatim below.

Lead check, 2026-12-11: W-405JGZ quote, FACTORY.md section 7 quote and frame 2g property 2 quote confirmed by grep. Q6 item 2 (BOOT provision 7 cites P27) dropped by the Lead: P27 says the person owns intent, which is provision 7's subject; the citation is right.

---

DIGEST t-10152PKP (scout, read-only; no journal tools run; nothing written)

STATUS FIRST: project knowledge is designed, not built in this checkout. Positive control: Glob `factory/data/*.yaml` returns secret-patterns.yaml and craft-pages.yaml only (no knowledge-keys.yaml, no onboarding-topics.yaml); Glob `factory/tools/*.py` and `**/.light-factory` return nothing; no factory/craft/onboarding.md. Owner W-5 open field: "project knowledge is card C3-6 (plan 1.6), not built". C4-12 (onboarding) was agreed by W-494PKP ("Да, сгласовываю", 10.12.2026); agreed is not built. The owns paths in the specs point at C:/QAFactory/forge2-repo, which I did not reach.

Q1 WHERE, FORMAT, WHO WRITES
- Store: `<project root>/.light-factory/knowledge.yaml`, one file, read before key `work_root`. Source: `forge/specs/20261125-forge2-light-factory-spec.md::2g Knowledge`; owner-facing: `forge/FACTORY.md::7. Знания проекта`: "Файл `knowledge.yaml` в папке `.light-factory/` проекта. Пишет его один инструмент."
- Two parts in the file. KEYS: a fact a tool or hook reads; its row in `factory/data/knowledge-keys.yaml` has `key`, `default`, `absent_means`, `asked_when`, `source_must_be`, `since`, `readers`. Value row: `key`, `value`, `by`, `source`, `seq`, optional `supersedes`. Key list (`forge/specs/20261125-forge2-light-factory-spec-part3.md::C3-6`): work_root, commands, linter, repositories, docs_place, evidence_place, parallel_max, test_timeout_s, stand, raise_permission, who_answers, stops_waived, accept_target, doc_language, marathon_minutes; plus caps (A1), mock_base (A7), change_ref (A8).
- ENTRIES: anything else the project knows. Shape (2g): `id` (`KN-<n>`), `text` ("the person's words verbatim, or the performer's one-line statement of a found practice"), `source`, `by`, `applies` (stage ids of stages.yaml, or `all`), `scope` (`project` | `story:<id>`), optional `link`, optional `supersedes`, `seq`.
- Source forms: `answer:<story>/<question id>` | `found:<how>` | `"<words verbatim>"`.
- Precedence (2g, part3 ADOPTION): person answer > found practice > factory default.
- Writer: `knowledge.py`, the ONE writer ("ONE writer `knowledge.py` (AR-14)"); commands get, set, add, applicable, list, plus library load() and applicable() (part3, C3-6 CLI section). Callers: a performer of any launch whose context is written by context.py (stage, group, relaunch) reads and writes (C3-6 CALLERS). A critic "reads only and puts what it found as a finding" (part3, C3-6 CALLERS). The person writes nothing directly; her words reach knowledge through the performer they reach, or through the session itself when no performer launch is left (C4-1 `stopped`, per C3-6 CALLERS).

Q2 WHEN WRITTEN
- Onboarding, stage `onboard` (C4-12, part3b): LOOK writes per topic via knowledge.py (a key with `found:<how>` where source_must_be allows, else an entry with `link`); ASK: answers become `answer:<qid>` entries; ANSWER: performer relaunch writes the answer, the "asked" entry is superseded; AGAIN: a second onboarding re-reads and appends with supersedes.
- Stages 1 and 2 first, and any stage that meets one: each project rule document found is recorded as an entry with `link`, never a copy (part3, C3-6 ADOPTION).
- Stage 2 exit, gate G2.2: "environment facts in knowledge, or "nothing new"" (frame section 3 table; record sections `knowledge_writes`, `exits`). FACTORY.md stage 2 exit: "новые факты о среде записаны в знания проекта или «нового нет»".
- Any stop: a new instruction in her answer (an environment with its address, a rule). Owner W-405JGZ: "Аген вполне в состоянии понять что окружение новое и его надо добавить в знания о проекте." Spec adds no road per answer (part3, C3-6 CALLERS; FACTORY §7).
- Limits: comparison and night runs refuse person-only keys; night answers never write (D-58HOU; FACTORY §5 item 5). Critic writes no entries.
- Agent-led path (no launch): per C4-12 the session follows the stages "by its own discipline, its tools still check", so knowledge.py remains callable; the cards I read do not spell out more.

Q3 HOW AN AGENT LEARNS WHAT IS KNOWN
- Delivery (2g property 2): "every live entry applying to a stage reaches its context whole, with its link". Selection: `applicable --stage <s> --story <id>` (live entries of the stage or `all`, scope project or this story, each with `rank`).
- Context mechanics (C3-2 keys row, part3): a fenced knowledge block; "the common knowledge line once under the fence" (the line names how to read and add project knowledge; FACTORY §7 and W-407JGZ); `knowledge.py` in the tool command lines. The constant's wording was not located in my reading.
- On request: "a performer needing an entry that applies to another stage reads it with `knowledge.py list` or `get`" (part3, C3-2 keys row). C4-12 AGAIN: "`list` is input, not delivery".
- Enforcement: each delivered entry owes one outcome row: `done` | `not_applicable` + why | `unavailable` + attempts | `asked` + question id; gate X7 checks presence (frame section 3).
- Owner's question W-407JGZ: "Знания о проекте лежат отдельно и подаются каждому этапу - а агенты знают как пополнять и пользоваться знаниями?"
- Look before asking, the rules cited: BOOT provision 6: "Project knowledge: onboarding looks at the project itself, asks at most ten main things and the rest once when first needed; an answer is remembered". BOOT provision 7: "The person is about intent: asked once, in plain words, only after the executor tried to find the answer; the answer is kept verbatim and reaches whoever acts on it (P27)". C4-12 LOOK: "none here" only after a positive control. C4-12 AGAIN: a topic covered by a live answer entry or key is "done ... never asked". Assignment row (forge/specs/20261211-stage-task-pointer-spec.md, d2, performer onboard; spec in revision, I read assignment rows only): "ask the person only what the project cannot show, within this stage's questions; write what you learn as project knowledge with how you found it."
- Citation defect: BOOT provision 7 cites P27. forge/PRINCIPLES.md P27 reads "Code owns data, the role owns judgement and outcome, the person owns intent." (ownership). The rule "before any question to a person the performer reads what the code left ... and asks only what only the person can know or decide" is P22.

Q4 STALE OR WRONG ENTRIES
- Append only: "a new word appends an entry or value with `supersedes`; the old stays with its source; never an overwrite" (2g property 4). A second `set` of a key gives a new row, old kept (part3 edges). `--supersedes` naming an unknown or already superseded id is refused (part3 edges). Superseded items are not listed by `applicable`; `list --all` shows both (part3 K5).
- Conflicts: both delivered with rank; higher applied, lower named in the outcome row (part3 ADOPTION ORDER).
- Linked documents are re-read at each use; a missing link gives outcome `unavailable` with the attempt (part3b edges).
- Unreadable knowledge.yaml: error naming the file, door "fix or remove it", never defaults (AR-28).
- Not in the cards read: any retire/delete command for an entry without a successor (commands listed: get, set, add, applicable, list); whether a found entry may supersede a person-sourced one.

Q5 SEVERAL AREAS OF ONE PROJECT (public site plus internal traders' system)
Result: NOT COVERED. No area, product or surface field exists in knowledge, keys, onboarding, the stand page or the record.
- Entry dimensions are only `scope` (project | story:<id>) and `applies` (stage ids). Positive control for the search shape: `\bareas?\b` case-insensitive matched 2 hits in forge/archive/20261208-onboarding-card-draft.md.
- Environments are modelled: `stand.variants` = "the project's environments -- test, dev, stage, a mock stand -- and build variants such as defective and clean, each a name with optional address, build-identity command, account, secret names, `sharing`, `reset`"; no `variants` gives one `default` (part3, stand row). Owner W-402JGZ: "у всех проектов есть несколько окружений: тест, дев, стейдж, моки и т.д." Check names its `variant` "when the project declares several (W-402JGZ)" (part2b, A9). These are environments, not areas: no field ties a variant to an area.
- Repositories: row "repositories (root, product/tests; per `product` root an optional `test_form`...)" (part3). Several product roots are possible; a root has no area or owner field.
- Singletons: commands, linter, stand, who_answers are one value per project (part3 key rows; `set <key>[.<field>]` allows fields, but no field names an area).
- Onboarding topics (C4-12 table, part3b): no area topic. The `risk` topic asks "Which areas hurt most if broken?" (risk areas, not product areas). Dropped: "mobile surface, integrations, product goal (found or the story's understanding)". Frame section 1 variety walk: "surface kind is an open knowledge entry (2g), no code reads it".
- Stand craft page (factory/craft/stand.md): "Which stand to use ... is the project's word or what you find in its files"; accounts come from "the account of the project's `stand` key (the person's alone)": one account per key or variant.
- Record: only `launches.knowledge_given` (2g) and `findings` with `about: onboard:<topic>`; no area field.
- Negative search (same shape, case-insensitive) over FACTORY.md, owner-words.yaml, PRINCIPLES.md, BOOT.md, COORDINATOR.md, spec frame and parts 2-10, pointer spec: "area" hits are card or tracker areas (owner-words 508, W-501PKP), part6 and part10 card and bug search "by area and symptom", and the risk topic. "component" and "surface" hits are test levels or code surfaces. Owner W-501PKP: report marking for "an area the owner named as risky at onboarding" was answered "нет".
- Only scenario found: legacy-factory-scenarios (forge/specs/reports/20261128-legacy-factory-scenarios.md) lists "несколько репозиториев" among unknown project forms, answer "Поискать образец в проекте..."; forge/worklist.yaml MAN-2 names "два репозитория". Scenarios, not design.

Q6 GAPS AND CONTRADICTIONS
1. Areas: undecided. A per-area rule could only be an entry whose `applies` is stage ids or `all` and whose `scope` is project or story: delivered to every stage, unscoped. This is my reading of 2g, not a stated rule. Per-area accounts, rules and environments have no key or field.
2. Citation: BOOT provision 7 "(P27)" versus PRINCIPLES P27 (ownership); the look-first rule is P22.
3. Not built: knowledge.py, knowledge-keys.yaml, onboarding-topics.yaml, craft/onboarding.md, the `.light-factory` marker (see STATUS).
4. No retire or delete command; supersede rights between found and person entries unstated.
5. Name collision: part3 K10 uses `stand.variants.stage.account`, where `stage` is an environment name, while elsewhere it is a pipeline stage.
6. Consistent (checked): W-494PKP's summary "one always, four when not found, one on a contradiction" matches the topic rows (rules always; commands, results, sources, risk when_open; conventions on a contradiction).
7. Length: the task asked for about 1800 words; CLAUDE.md caps a final message at 2,000 characters. I followed the task's length; the Lead decides the conflict.
Lead's verification quote: W-405JGZ, "Аген вполне в состоянии понять что окружение новое и его надо добавить в знания о проекте." (forge/owner-words.yaml, key W-405JGZ).

TRAIL
Greps (case-insensitive, repo root or named globs): "project knowledge" (89 hits in 51 files); `project.knowledge|knowledge.base|знани` (395 in 90 files); `knowledge|знани` in forge/FACTORY.md (11), forge/owner-words.yaml (25), factory/ (9, positive); `2g Knowledge|knowledge\.yaml|knowledge-keys|knowledge_given|knowledge\.py` over forge/specs/20261125-forge2-light-factory-spec*.md; `P27` repo-wide (30 files) and `^- P27` in forge/PRINCIPLES.md; `\bareas?\b`, `\bcomponents?\b|компонент|\bsurfaces?\b|\bmodules?\b`, `variants` over the 2026112x spec set, FACTORY.md, owner-words.yaml, PRINCIPLES.md, BOOT.md, COORDINATOR.md, pointer spec (controls: archive onboarding-card draft); retire/withdraw/unset/delete/remove near knowledge (control: `supersedes` 8 hits in part3); `несколько (репозитор|продукт|сайт)|трейдер|trader|публичн|two products|several repos` over forge/ (hits in owner-words, worklist, legacy scenarios, nfr plan, unrelated); `common knowledge line`; W-id lookups in owner-words.yaml.
Globs: factory/data/*.yaml (2, control); factory/tools/*.py (0); **/.light-factory (0); factory/craft/*.
Files read: forge/FACTORY.md (section 7, lines 210-226); forge/specs/20261125-forge2-light-factory-spec.md (2g, section 1 variety walk); forge/specs/20261125-forge2-light-factory-spec-part3.md (C3-2 keys row, C3-6 and C3-7 sections, stand and repositories key rows, adoption and CLI); forge/specs/20261125-forge2-light-factory-spec-part3b.md (C4-12 section, C4-13 via grep, edges via grep); forge/specs/20261125-forge2-light-factory-spec-part2b.md and part4-2.md (grep, A9 and common-line hits); forge/BOOT.md (provisions); forge/PRINCIPLES.md (P17-P24, P27); factory/craft/stand.md; forge/owner-words.yaml (W-304, W-313, W-359, W-360, W-402JGZ, W-405JGZ, W-407JGZ, W-494PKP, W-501PKP); forge/specs/20261211-stage-task-pointer-spec.md (d2 assignment rows only, grep).

Not done
- The text of the C3-2 common knowledge constant: not located; the spec names its content only.
- C3-1, C4-1, C4-3 (ask.py question path, `stopped`), C4-15 (resolver): read only through grep hits.
- Archive recon and reviews: not read beyond grep hits; treated as superseded by the active specs.
- The pointer spec is in revision: assignment rows only, as directed.
- Owner words W-453JGZ, W-381 (document language): not read; not needed for Q1-Q6.
- Live state of C:/QAFactory/forge2-repo: not reached from this session; "not built" is the checkout's state only.
- No runtime measurement: the design is unbuilt, so nothing could run.
