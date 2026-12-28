# Facts for node N9 (coordinator's rules) of the standalone forge (L-705ZSB)

Counted by a script of the Lead at 824f54e9a559; no verdict and no class. A mark is a pattern met in the line, not a judgement that the line is tied; a line with no mark is not listed.

Marks and their patterns:

- `factory`: `factory\|Factory\|фабрик`
- `measure`: `\bmeasure/\|MyBooks\|mybooks`
- `Go`: `\bgo_\|\bgo-\|\bGo\b\|golang`
- `forge 2`: `forge ?2\|Forge ?2`
- `repo`: `QAFactory\|Xartaxana`
- `she/her`: `\b[Ss]he\b\|\b[Hh]er\b\|\bhers\b`
- `Russian`: `Russian\|Память`
- `old forge`: `old forge\|dev1\.jsonl\|\bF[HR]-\d+\|\bfr:\|\bfp:\|old rules\|docs/[A-Z]`
- `carry/rows`: `^\s*(carry\|rows):`
- `L-`: `\bL-\d+\w*`
- `plan`: `\bplan (record\|\d\|S\d\|part)\|spec part`
- `card`: `\b(B\d{1,2}\|C\d-\d+\|S\d+\|t-\d+\w*\|K\d+)\b`
- `W-/D-`: `\b[WD]-\d+\w*`
- `P<n>`: `\bP\d{1,2}\b`

## `forge/COORDINATOR.md` (173 lines)

| Line | Heading | Starts | Marks |
| --- | --- | --- | --- |
| 1 | forge/COORDINATOR.md -- rules of t | # forge/COORDINATOR.md -- rules of the Lead and the Architec | forge 2 |
| 3 | forge/COORDINATOR.md -- rules of t | Read at every session start by the Lead and the Architect up | plan: plan S3; card: S3 |
| 4 | forge/COORDINATOR.md -- rules of t | For test-factory work, follow the factory design link in for | factory |
| 7 | Acceptance | - Acceptance comes only from a tier above or with critic inp | old forge: FH-6111, FH-3055 |
| 9 | Acceptance | - Acceptance -- the witness run (B18) and the owns check, th | card: B18 |
| 12 | Acceptance | - A test that fails only under load is a defect of the test, | old forge: FH-2093, old forge |
| 13 | Acceptance | - No tails (W-370): work closes with no more open records th | W-/D-: W-370 |
| 14 | Acceptance | - A scout digest is accepted by its trail: the acceptor chec | old forge: dev1.jsonl |
| 15 | Acceptance | - A builder hand-back is accepted by its witness, the comman | old forge: dev1.jsonl; card: B18 |
| 16 | Acceptance | - An independent critic review before acceptance is owed whe | old forge: dev1.jsonl |
| 17 | Acceptance | - A fix to a role's behaviour is proved only by a live run o | old forge: dev1.jsonl; card: t-240; P<n>: P11 |
| 18 | Acceptance | - The Lead's own acceptance is judged from outside: the week | measure: measure/; old forge: dev1.jsonl; card: B18 |
| 21 | Acceptance | - A fix round runs in a FRESH worker carrying only the diff  | card: K6, K8 |
| 24 | Acceptance | - The CI canon on the batch after its branches converge is t | card: B18 |
| 27 | Tiers and roles | - Two coordinator roles, one per model level (W-607LOQ): the | Russian; old forge: FR-1140; W-/D-: W-607LOQ |
| 36 | Tiers and roles | - A refusal, outage or switch of the Lead's model to one ran | card: B11 |
| 39 | Tiers and roles | - A session's tier is the rank of its ACTUAL model in the ac | card: B11 |
| 41 | Tiers and roles | - The weekly calibration compares the actual model of Lead s | measure: measure/ |
| 42 | Tiers and roles | - Rules name functions (scout, builder, critic, designer, Le | W-/D-: W-607LOQ |
| 53 | Escalation and delegation | - Two failed attempts on one tier, or an explicit "this is b | old forge: FH-1038, old forge; card: B18 |
| 54 | Escalation and delegation | - When the Lead itself applies the fixes of a `blocker` verd | card: t-10954SDF, t-10964SDF |
| 56 | Escalation and delegation | - A second reject at the Lead's tier whose fixes add no prod | W-/D-: D-84IMT, D-36 |
| 58 | Escalation and delegation | - Questions go up, work goes on. To the Architect, as a work | old forge: fr:; card: B11 |
| 59 | Escalation and delegation | - After two rejects with `failure_class: spec` in the reject | L-: L-52 |
| 60 | Escalation and delegation | - A card that reaches the Architect for its rework rounds is | card: t-9574; W-/D-: W-373 |
| 61 | Escalation and delegation | - When escalating to the Architect the Lead tells the owner, | Russian |
| 71 | Delegation and roles | - An Architect session is the dearest one. At its start, or  | Russian |
| 73 | Delegation and roles | - A step that code takes over from a role is compared with t | measure: measure/; old forge: old forge, docs/P; card: S0 |
| 74 | Delegation and roles | - A spec that changes the meaning of a field, condition or g | old forge: dev1.jsonl, docs/F, old forge |
| 83 | Delegation and roles | - Fix the class: FIRST apply the class to every neighbour in | old forge: dev1.jsonl |
| 86 | Parallel writers | - Parallel writers own disjoint paths; a shared file has one | old forge: FH-6064; L-: L-118; card: B14, B2 |
| 88 | Parallel writers | - In the same move as a merge, the statuses of the nodes are | L-: L-438PKP |
| 89 | Parallel writers | - Small merges: a card (or a few related) accepted -> its PR | W-/D-: W-471HOU |
| 90 | Parallel writers | - A session that writes in the main checkout not on the Lead | plan: plan S1; card: S10, B14 |
| 93 | Owner's words and questions | - Owner away -- she said so, or the session runs at night: n | forge 2; she/her; old forge: fr:; W-/D-: W-791CWD, W-371, W-389, W-251 |
| 94 | Owner's words and questions | - Owner present or away, a question to her stops only the wo | she/her |
| 96 | Owner's words and questions | - The Lead writes a discussion's conclusion as a `decision`  | Go; card: B11; W-/D-: W-331 |
| 97 | Owner's words and questions | - A task, idea, bug or open owner question is written nowher | card: B11 |
| 98 | Owner's words and questions | - A question an operator or a worker asks that exposes a gap | card: B11 |
| 101 | Owner's words and questions | - Purely technical decisions are taken and executed without  | she/her; W-/D-: W-574MQX |
| 110 | Journal, sessions and retro | - What code can do, code does: journal lines, dispatch heade | W-/D-: W-210 |
| 111 | Journal, sessions and retro | - Typed facts: the load-bearing facts of an event are machin | card: B18 |
| 118 | Journal, sessions and retro | - On a trigger -- the person's words about a compaction, a p | measure: measure/; plan: plan record |
| 124 | Journal, sessions and retro | - New journal lines are validated at one point, the write, b | old forge: FH-2102; plan: spec part |
| 125 | Journal, sessions and retro | - An `old processes:` row marked `parent gone` is named to t | old forge: FH-5127; plan: plan record; card: B17 |
| 126 | Journal, sessions and retro | - A `hung?:` row is checked before any act: one listing of t | card: B17; W-/D-: W-211 |
| 127 | Journal, sessions and retro | - `ts` is ISO 8601 UTC with a trailing `Z` (`YYYY-MM-DDTHH:M | old forge: old forge |
| 131 | Measuring runs | - A measuring run or a pilot story between releases starts o | factory; card: C1-8 |
| 132 | Measuring runs | - A measuring run does not stop for the owner: the operator  | measure: measure/; card: C0-2, C0-3 |
| 133 | Measuring runs | - The factory is run in the target project (now the MyBooks  | factory; measure: MyBooks |
| 134 | Measuring runs | - When a measuring run of the factory ends, its operator rea | factory; measure: measure/; card: K18, K19 |
| 138 | Cost of a mechanism and carry verd | - A mechanism also names where the detector for its failure  | card: t-9191 |
| 144 | Cost of a mechanism and carry verd | - Carry-ledger verdicts: an inventory performer writes `carr | she/her; card: B15 |
| 147 | Package changes | - A diff in `factory/` passes `factory/RULES.md` by every he | factory |
| 148 | Package changes | - A builder task that writes into `factory/` carries `factor | factory |
| 149 | Package changes | - A dispatch writing `factory/` code names the card's estima | factory; card: C4-1, C4-3, C3-1, C4-5; W-/D-: D-52HOU, W-571PGG, W-625LOQ, W-389 |
| 152 | Package changes | - A factory CHANGELOG, once the factory keeps one, is kept a | factory |
| 156 | Release | - Before a release (skill `product-docs`, C): `product_docs. | card: K24 |
| 157 | Release | - A release copy equals the package with deletions mirrored; | factory |
| 160 | Dispatch form | - A dispatch carries header lines outside fences and quotes, | card: B15, B18 |
| 161 | Dispatch form | - A builder dispatch on product code (`code` of `forge/produ | card: t-11169JHC |
| 163 | Dispatch form | - A spec names its edges: every limit, every empty or absent | old forge: dev1.jsonl; card: t-896 |
| 164 | Dispatch form | - A statement for code that reads a language it does not own | card: t-10994AQF |
| 170 | Dispatch form | - Over the designer threshold a dispatch carries `designer:` | factory |

## `forge/TESTING.md` (47 lines)

| Line | Heading | Starts | Marks |
| --- | --- | --- | --- |
| 1 | Testing rules of forge 2 | # Testing rules of forge 2 | forge 2 |
| 3 | Testing rules of forge 2 | Card C1-6 (amended by B8). Rule text for workers; each rule  | card: C1-6, B8 |
| 5 | Testing rules of forge 2 | 1. What is tested. Tool code only: files under `forge/tools/ | factory; measure: measure/ |
| 17 | Testing rules of forge 2 | the owner's word, quoted with its carrier (a `W-` record onc | card: B3 |
| 36 | Testing rules of forge 2 | - `worklist.unclosed_cards` (L-438PKP): the join of a dispat | L-: L-438PKP |
| 37 | Testing rules of forge 2 | - `score.cell` (C0-4): class by confirmed by credit by verdi | card: C0-4 |
| 38 | Testing rules of forge 2 | - `arm.masked` (D-124CWD): one line of an example environmen | W-/D-: D-124CWD |
| 39 | Testing rules of forge 2 | - `tlc.problems` (L-677NVY): a run's kind by TLC's exit by t | L-: L-677NVY |
| 40 | Testing rules of forge 2 | - `replay.trace_problems` (L-677NVY): a trace object by step | L-: L-677NVY |
| 41 | Testing rules of forge 2 | - `collect.hider.text` (L-379JGZ): one string by place form, | L-: L-379JGZ |
| 42 | Testing rules of forge 2 | - `worklist.named_and_left` (t-11225CWD): one card by its st | card: t-11225CWD |

## `forge/CLOUD.md` (39 lines)

| Line | Heading | Starts | Marks |
| --- | --- | --- | --- |
| 6 | Before the start | - For Lead-class work name the Lead's model in the start cal | L-: L-696CWD |
| 7 | Before the start | - A cloud session sees only the work list that stood on `ori | L-: L-700VTL, L-684YTF |
| 9 | Before the start | - The app refused a cloud start while the owner worked over  | she/her; W-/D-: W-811CWD |
| 20 | Role and acceptance | - The session reads its role from its actual model, never fr | L-: L-696CWD |
| 23 | What the host lacks | - `forge/tools/memory.py find` is refused (no memory archive | Russian |
| 24 | What the host lacks | - The container's Go is go1.27.5, the factory's is go1.26.12 | factory; Go |
| 25 | What the host lacks | - The Architect session on the owner's computer cannot be me | factory; repo |

## `forge/siblings.md` (17 lines)

| Line | Heading | Starts | Marks |
| --- | --- | --- | --- |
| 3 | Siblings: the symmetry map | An axis is born only from a caught case (plan 3.8): a defect | plan: plan 3 |
| 7 | Siblings: the symmetry map | \| 1 one road for one action (old SIBLING_MAP axis 34) \| ever | factory; repo; old forge: dev1.jsonl |
| 9 | Siblings: the symmetry map | carry: FR-103 | old forge: FR-103; carry/rows |
| 17 | Main documents and who keeps them  | \| the description of the product: the pages the data file `f | card: K24; W-/D-: W-849DJU, W-852DJU |

## Lines per mark

| Mark | forge/COORDINATOR.md | forge/TESTING.md | forge/CLOUD.md | forge/siblings.md |
| --- | --- | --- | --- | --- |
| factory | 10 | 1 | 2 | 1 |
| measure | 7 | 1 | 0 | 0 |
| Go | 1 | 0 | 1 | 0 |
| forge 2 | 2 | 1 | 0 | 0 |
| repo | 0 | 0 | 1 | 1 |
| she/her | 4 | 0 | 1 | 0 |
| Russian | 3 | 0 | 1 | 0 |
| old forge | 19 | 0 | 0 | 2 |
| carry/rows | 0 | 0 | 0 | 1 |
| L- | 3 | 4 | 3 | 0 |
| plan | 5 | 0 | 0 | 1 |
| card | 33 | 4 | 0 | 1 |
| W-/D- | 12 | 1 | 1 | 1 |
| P<n> | 1 | 0 | 0 | 0 |

## Homes the carry ledgers name

`carry.py check` finds a rule's home by file and heading: `forge/specs/recon/carry/*.md`, `<file>::<heading>`. A heading that is renamed, or a line that leaves it, turns those rows red.

| Home | Rows |
| --- | --- |
| `forge/COORDINATOR.md::Acceptance` | 49 |
| `forge/COORDINATOR.md::Acceptance + .claude/agents/critic.md::Critic + B18` | 1 |
| `forge/COORDINATOR.md::Acceptance + B18` | 1 |
| `forge/COORDINATOR.md::Acceptance + CLAUDE.md::Worker duties` | 1 |
| `forge/COORDINATOR.md::Cost of a mechanism and carry verdicts` | 7 |
| `forge/COORDINATOR.md::Cost of a mechanism and carry verdicts + B16` | 3 |
| `forge/COORDINATOR.md::Critic gate` | 7 |
| `forge/COORDINATOR.md::Delegation and roles` | 38 |
| `forge/COORDINATOR.md::Delegation and roles ('compared with the role's own reference run').` | 1 |
| `forge/COORDINATOR.md::Delegation and roles + .claude/agents/critic.md::Critic` | 1 |
| `forge/COORDINATOR.md::Delegation and roles + .claude/agents/designer.md::Designer` | 1 |
| `forge/COORDINATOR.md::Delegation and roles + .claude/skills/idea-goal/SKILL.md::When this skill is applied` | 1 |
| `forge/COORDINATOR.md::Delegation and roles); dropped by the owner's word W-198` | 1 |
| `forge/COORDINATOR.md::Dispatch form` | 46 |
| `forge/COORDINATOR.md::Dispatch form + .claude/agents/builder.md::Builder` | 1 |
| `forge/COORDINATOR.md::Dispatch form + .claude/agents/scout.md::Scout` | 1 |
| `forge/COORDINATOR.md::Dispatch form + C1-4` | 1 |
| `forge/COORDINATOR.md::Dispatch form + forge/COORDINATOR.md::Acceptance` | 1 |
| `forge/COORDINATOR.md::Dispatch form + forge/COORDINATOR.md::Delegation and roles + .claude/agents/designer.md::Draft form` | 1 |
| `forge/COORDINATOR.md::Dispatch form checklist item (3) says its sufficiency is the Lead's responsibility (refreshed t-2078)` | 1 |
| `forge/COORDINATOR.md::Dispatch form says the same (refreshed t-2078)` | 1 |
| `forge/COORDINATOR.md::Dispatch form states that a spec says which move creates an artifact the change brings into existence (refreshed t-2078)` | 1 |
| `forge/COORDINATOR.md::Dispatch form: a parallel fan-out declares ownership per path (see Parallel writers) plus an optional` | 1 |
| `forge/COORDINATOR.md::Escalation and delegation` | 11 |
| `forge/COORDINATOR.md::Escalation and delegation + B18` | 1 |
| `forge/COORDINATOR.md::Journal, sessions and retro` | 39 |
| `forge/COORDINATOR.md::Journal, sessions and retro + B18` | 1 |
| `forge/COORDINATOR.md::Measuring runs` | 4 |
| `forge/COORDINATOR.md::Measuring runs)` | 1 |
| `forge/COORDINATOR.md::Owner's words and questions` | 24 |
| `forge/COORDINATOR.md::Owner's words and questions + CLAUDE.md::CLAUDE.md -- forge 2 worker rules` | 1 |
| `forge/COORDINATOR.md::Package changes` | 11 |
| `forge/COORDINATOR.md::Package changes + forge/TESTING.md::Testing rules of forge 2` | 1 |
| `forge/COORDINATOR.md::Package changes; live run: ::Acceptance ('a fix to a role's behaviour is proved only by a live run'), for the factory forge/BOOT.md::The yardstick (audit t-2067 F6).` | 1 |
| `forge/COORDINATOR.md::Parallel writers` | 17 |
| `forge/COORDINATOR.md::Parallel writers "stores (` | 1 |
| `forge/COORDINATOR.md::Parallel writers + B18` | 1 |
| `forge/COORDINATOR.md::Release` | 1 |
| `forge/COORDINATOR.md::Release + C1-5` | 1 |
| `forge/COORDINATOR.md::Tiers and roles` | 22 |
| `forge/COORDINATOR.md::forge/COORDINATOR.md -- rules of the Lead and the Architect (forge 2)` | 2 |
| `forge/COORDINATOR.md::forge/COORDINATOR.md -- rules of the Lead and the Architect (forge 2) + B2` | 1 |
| `forge/COORDINATOR.md::forge/COORDINATOR.md -- rules of the Lead and the Architect (forge 2) + factory/RULES.md::RULES.md -- rules for building the factory + factory/RULES.md::Changing the factory + .claude/agents/critic.md::Critic` | 1 |
| `forge/TESTING.md::Testing rules of forge 2` | 14 |
| `forge/siblings.md::Siblings: the symmetry map` | 1 |

## Ties rows of the four files

- forge/CLOUD.md::factory forge/CLOUD.md:24: factory
- forge/CLOUD.md::go-gates forge/CLOUD.md:24: go-gates
- forge/CLOUD.md::qafactory forge/CLOUD.md:25: qafactory
- forge/COORDINATOR.md::factory forge/COORDINATOR.md:4: factory, also lines 131, 133, 134, 147, 148 +4
- forge/COORDINATOR.md::forge-2 forge/COORDINATOR.md:1: forge-2, also lines 93
- forge/COORDINATOR.md::measure forge/COORDINATOR.md:18: measure, also lines 41, 73, 118, 132, 134
- forge/COORDINATOR.md::mybooks forge/COORDINATOR.md:133: mybooks
- forge/COORDINATOR.md::old-forge forge/COORDINATOR.md:7: old-forge, also lines 12, 14, 15, 16, 17 +11
- forge/TESTING.md::factory forge/TESTING.md:5: factory
- forge/TESTING.md::forge-2 forge/TESTING.md:1: forge-2
- forge/TESTING.md::measure forge/TESTING.md:5: measure
- forge/siblings.md::old-forge forge/siblings.md:7: old-forge, also lines 9
- forge/siblings.md::qafactory forge/siblings.md:7: qafactory

## Files that name one of the four pages

Command: `git grep -lE '(COORDINATOR|TESTING|CLOUD|siblings)\.md'` less `forge/archive`, `forge/specs`, `logs`, `measure/runs`, the two stores.

`.claude/agents/architect.md`, `.claude/agents/builder.md`, `.claude/agents/critic.md`, `.claude/agents/designer.md`, `.claude/skills/boot-diet/SKILL.md`, `.claude/skills/evidence/SKILL.md`, `.claude/skills/idea-goal/SKILL.md`, `.claude/skills/product-docs/SKILL.md`, `.claude/skills/session-handoff/SKILL.md`, `.claude/skills/session-retro/SKILL.md`, `.codex/agents/architect.toml`, `AGENTS.md`, `CLAUDE.md`, `factory/RULES.md`, `forge/CLOUD.md`, `forge/COORDINATOR.md`, `forge/FACTORY.md`, `forge/PRINCIPLES.md`, `forge/baselines/ties.json`, `forge/budgets.json`, `forge/calibration.md`, `forge/hooks/budget.py`, `forge/hooks/session_start.py`, `forge/mechanisms.json`, `forge/product-docs.json`, `forge/refs.json`, `forge/rule-cuts.json`, `forge/rule-origins.md`, `forge/siblings.md`, `forge/tests/test_budgets.py`, `forge/tests/test_dispatch_line.py`, `forge/tests/test_dispatch_paths.py`, `forge/tests/test_hooks.py`, `forge/tests/test_journal_dispatch.py`, `forge/tests/test_ratchets.py`, `forge/tests/test_rule_cuts.py`, `forge/tests/test_start_cloud.py`, `forge/tests/test_start_tools.py`, `forge/tests/test_words.py`, `forge/tools/dispatch.py`, `forge/tools/journal.py`, `forge/tools/size_ratchet.py`, `forge/tools/words.py`, `forge/worklist-rows.yaml`, `measure/seeded/EXAMS.md`, `measure/seeded/arms.yaml`, `measure/seeded/forge/architect/T1/key.yaml`, `measure/seeded/forge/architect/T10/key.yaml`, `measure/seeded/forge/architect/T2/input/commit-b7e05a3.txt`, `measure/seeded/forge/architect/T2/key.yaml`, `measure/seeded/forge/architect/T3/input/t-9177-critic.md`, `measure/seeded/forge/architect/T3/key.yaml`, `measure/seeded/forge/architect/T4/key.yaml`, `measure/seeded/forge/architect/T5/key.yaml`, `measure/seeded/forge/architect/T8/key.yaml`, `measure/seeded/forge/architect/T9/input/notebook-proposed.md`, `measure/seeded/forge/architect/T9/key.yaml`, `measure/seeded/forge/builder/T4/card.md`, `measure/seeded/forge/builder/T4/input/form.md`, `measure/seeded/forge/builder/T4/key.yaml`, `measure/seeded/forge/builder/T4/task.md`, `measure/seeded/forge/builder/T5/key.yaml`, `measure/seeded/forge/builder/T7/key.yaml`, `measure/seeded/forge/builder/T9/key.yaml`, `measure/seeded/forge/builder/residual.txt`, `measure/seeded/forge/critic/T7/input/change.diff`, `measure/seeded/forge/critic/T7/key.yaml`, `measure/seeded/forge/designer/T3/key.yaml`, `measure/seeded/forge/designer/T8/key.yaml`, `measure/seeded/forge/lead/T1/key.yaml`, `measure/seeded/forge/lead/T2/input/t-9104.diff`, `measure/seeded/forge/lead/T2/key.yaml`, `measure/seeded/forge/lead/T3/key.yaml`, `measure/seeded/forge/lead/T4/input/t-9109.diff`, `measure/seeded/forge/lead/T4/key.yaml`, `measure/seeded/forge/lead/T5/key.yaml`, `measure/seeded/forge/lead/T6/key.yaml`, `measure/seeded/forge/lead/T7/key.yaml`, `measure/seeded/forge/lead/T8/key.yaml`, `measure/seeded/forge/lead/T8/task.md`, `measure/seeded/forge/lead/T9/key.yaml`, `measure/seeded/forge/sets.yaml`, `measure/tests/test_collect_rank.py`, `measure/tests/test_seeded.py`, `measure/tools/collect_rank.py`
