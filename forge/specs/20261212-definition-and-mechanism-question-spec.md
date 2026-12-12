# Spec: the factory's definition in one home, the two axes, and the question to every mechanism (t-10166PKP r0)

## Revision r1

r1 (t-10176PKP; forge/specs/reviews/20261212-definition-and-mechanism-question-review.md): F-2 -> r1, f1 NEW unpinned, DoD bullet 3 only `ls factory/tools`, c4 dropped, a factory/tools reader line -> s1, s2, small choices, Readers; F-3 -> q2 NEW + RULES E key -> s2, E; F-4 -> b3 NEW (+43 B) + BOOT E key -> s2, E; F-5 -> one `free agent:` line -> s1; F-6 -> F1 (a) bracket -> Forks; F-7 -> N1 owns visual/README.md, pair v1, E key, DoD bullets 1 and 9, Readers -> s1, s2, E; F-8 -> pair f5, E keys, c5 -> s1, s2, E; F-1 and section 3 wait for the owner's answer on BOOT.

Intent: audit fixes plan forge/specs/20261212-audit-fixes-plan.md items 10 and 11 (phase C); the owner's answer W-524PKP ("1 а": the audit's working definition verbatim, section 1 of forge/specs/reports/20261212-audit-light-qa-factory.md); W-523PKP (the agent-led path is the flow's fallback launch, not a free request); P32 (the free request is the main mode). Form of E keys reused from forge/specs/20261211-stage-task-pointer-spec.md (td-1/witness.py). English except the NEW texts of forge/FACTORY.md (owner-facing, Russian), LF.

designer: this file (r0, for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (a designer spec of forge and factory document texts, no card carry).

## 1. Scope, nodes, invariants, variety

Goal. One meaning of "what the factory is" across the main documents, with ONE home: the audit's definition, Russian, verbatim, in forge/FACTORY.md section 1. BOOT and README link that home with one English line each and restate nothing. FACTORY section 2 is restated on two axes: who picks the path (the person: a skill, or chat) and who leads a chosen flow (code, or the agent as the fallback); the free request stands apart from the flow fallback. README and the FACTORY head say what is true now. Every factory node also answers what it gives an agent outside a flow (BOOT "Every node answers" line, factory/RULES.md `free agent:` answer).

Nodes (paths from /home/user/Forge2-for-QAFactory):
- N1 texts (builder). owns: README.md (pairs r1-r4), forge/BOOT.md (b1-b3), forge/FACTORY.md (f1-f5: the head status paragraph, section 1, section 2 from its heading through the free-request paragraph, the agent-led path paragraph's head), factory/RULES.md (q1, q2), visual/README.md (v1). Lands BEFORE the free-path spec's N4 (forge/specs/20261212-free-path-blocks-spec.md, the Lead's edit of FACTORY section 2) -- fork F2.
- N2 witness: /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py unchanged, `python3 -I <witness.py> <root> forge/specs/20261212-definition-and-mechanism-question-spec.md`; no second reader.

DoD (N1):
- Before the edit, each OLD (or each anchor of an anchored block) counts 1 by `str.count` over the file read as UTF-8 (`python -B -c "import sys;print(open(sys.argv[1],encoding='utf-8').read().count(sys.argv[2]))" <file> "<OLD>"`); after, 0 -- except b1 and v1, whose NEW keeps the OLD as its prefix (it stays 1). A miss returns the node, never a guess.
- The two definition lines in f2 are COPIED BY BYTES from the audit file (the lines starting `> Лёгкая` and `> В свободном запросе`, and the `>` line between them), never retyped.
- r1 and f1 values (no factory/tools folder) are measured on the build day: `ls factory/tools`; when they differ from the NEW text below, the measured values are written and the report says so.
- Witness PASS on E (factory/RULES.md stays ASCII, no CR).
- `python -B forge/tools/size_ratchet.py` green: boot_page at most 5120 (estimate after: 5064, section 3) and rules_coordinator at most 60928 (estimate, not verified, section 3). A red row stops the node: no line is cut to fit; it returns to the Lead (fork F1 numbers).
- `python -B forge/tools/words.py check` green (no W/D id on a BOOT line; every id in FACTORY exists and is live).
- `python -B forge/tools/rule_cuts.py --base <commit before N1>` green, or the commit carries `rule-reworded: "<old gist>" -- "<new gist>"` for b2, b3 or q2 as it prints.
- `python -B forge/tools/refs.py check` green.
- `git diff --stat` shows only the five N1 files; `wc -c forge/BOOT.md` before and after in the report; the report walks factory/RULES.md headings touched (Universality across projects; Writing factory code) as RULES Changing the factory asks.

test: (strongest first) td-1/witness.py over E | expected from: this spec E; `python -B forge/tools/size_ratchet.py` | budgets.json rows boot_page, rules_coordinator; `python -B forge/tools/words.py check` | words.py boot_findings, factory_design_findings; `python -B forge/tools/rule_cuts.py` | forge/rule-cuts.json; `python -B forge/tools/refs.py check` | refs.json path_scan. No pytest: texts only.

Invariants touched (frame section 1, factory/RULES.md, BOOT) -> how kept -> change check:
- BOOT provision 2 "one home per rule" and calibration.md reading 33(h) (a rule restated outside its home) -> the definition stands only in FACTORY section 1; BOOT, README, RULES and visual/README.md carry no copy -> E `absent_re` on each.
- factory/RULES.md Universality across projects, the "Every factory node" line -> still two labelled answers; the `free agent:` answer gains the outside-a-flow part (F5 (a)) -> E present; critic.md, designer.md and COORDINATOR point to this line and are unchanged.
- factory/RULES.md Writing factory code, "A missing route or launch profile leaves an agent-led path" -> reworded to the meaning of W-523PKP (q2) -> E present/gone; rule_cuts green or `rule-reworded`.
- Frame section 1 axis 8 (no runner -> agent-led path, the route's stages by the agent's discipline) -> unchanged and still true: it is the flow fallback.
- P31 one road -> one home, one link form (a plain link to the file and its section number), one answer label set; P32 -> the definition and section 2 put the free request first.
- BOOT ceiling (budgets.json boot_page) -> estimate 5064 of 5120; RULES ASCII (CLAUDE.md, C1-2) -> witness byte check.

Checks added or altered (owner, class): the `free agent:` answer's outside-a-flow part (judgment: the critic on a plan or diff gate, accepted by the Lead; judgment, P27); E keys (data; presence, xref). No code check is added.

Direction of error. The `free agent:` answer takes a more consequential role (a critic blocks on a missing answer, critic.md). It errs toward MORE returns: a factory node that answers only the old half is returned for the outside-a-flow part; it never lets a route-only demand reach every path silently. Adversarial inputs: a gate of the story route -> "gives nothing outside a flow; demands only on route `story`" passes; a hook on every write -> must say what it gives a free request and that it works with no stages; a craft page -> "the page itself, read on its action"; a node that claims "no demand outside a flow" while its check reads a stage list -> the critic reads the check (judgment), no code verdict; a spec already in flight with the old answer form -> returned only at its next gate, never re-opened for this alone (small choice c6).

Variety walk (frame section 1). Axes 1-9, 11-13: variety: none -- the spec changes builder and owner documents; no project shape is read, fixed or narrowed. Axis 10 (person-doc language; package text English): FACTORY stays Russian (owner-facing forge document), BOOT, README's English part and RULES stay English; RULES ASCII is checked by the witness. Nothing narrows.

project differs: n/a -- package-internal: the RULES wording fixes no path, format, list, order or limit a project holds; FACTORY, BOOT and README are forge documents.
free agent: no -- texts only; outside a flow it gives an agent nothing at run time: it is the rule that makes every later mechanism say what it gives the free agent's own path and keep route demands on the route.

## 2. Pairs

A single-line OLD is quoted whole. An anchored block is replaced from its first anchor line through its last anchor line inclusive; each anchor occurs once (Grep, trail).

### README.md

r1 status. OLD ``Status: the plan is approved. The light factory itself is not built yet.`` NEW (one line):
```text
Status: the plan is approved and the factory is being built. Its craft pages in [factory/craft](factory/craft) and data files in [factory/data](factory/data) grow card by card; there is no factory/tools folder yet.
```

r2 what the factory is. Anchored block, 3 lines: first ``- **The light factory** (not built yet) -- the QA factory rebuilt: work goes in stages, each stage in a fresh``, last ``  each stage does not hinder the performer inside the stage and does not let unfinished work pass.`` NEW (one line):
```text
- **The light factory** -- the QA factory rebuilt; what it is stands in one home, in the words the owner chose (Russian): [forge/FACTORY.md, section 1](forge/FACTORY.md).
```

r3 the pictures line restates nothing. OLD ``The main idea in pictures: [visual](visual/README.md) -- craft pages tell the agent how to test; project knowledge tells it how to test here.`` NEW ``The main idea in pictures: [visual](visual/README.md).``

r4 phases (F4 (a)). Anchored block, 7 lines: first ``| Phase | What | State |``, last ``| 4 | cards C4-* of the spec | not started |``. NEW (8 lines):
```text
| Phase | What |
|---|---|
| 0 | place, measuring projects, arm launcher, free-agent baseline (cards C0-*) |
| 1 | rules, ratchets, token tools, hooks, CI (cards C1-*) |
| 2 | craft pages, seeded sets and measuring runs (cards C2-* of the spec) |
| 3 | cards C3-* of the spec |
| 4 | cards C4-* of the spec |

The state of each phase's cards and tasks lives in one place, [forge/worklist.yaml](forge/worklist.yaml) (the board above shows it); it is not copied here.
```

### forge/BOOT.md

b1 the link line (F1 (a)). OLD ``We build the light test factory, set out in nine provisions below`` NEW ``We build the light test factory, set out in nine provisions below; what it is, in the words the owner chose, has one home: [FACTORY.md section 1](FACTORY.md)`` (+92 B).

b2 provision 1 scoped to a flow (F3 (a)). OLD ``1. Work goes in stages: `` NEW ``1. A flow's work goes in stages: `` (the rest of the line byte-identical; +9 B).

b3 the mechanism question (item 11). OLD ``Every node answers: what if the project does it otherwise, and is the factory here not worse than the free agent`` NEW ``Every node answers: what if the project does it otherwise, is the factory here not worse than the free agent, and what does it give an agent outside a flow`` (+43 B).

### forge/FACTORY.md

f1 the head status. OLD: the whole line beginning ``**Состояние на сегодня.** Это проект, а не построенная фабрика`` (one line). NEW (one line):
```text
**Состояние.** Фабрика строится: страницы ремесла (страница ремесла — инструкция агенту: как делать работу и по чему её проверят, BOOT, положение 2) появляются в `factory/craft/`, их указатель и другие данные — в `factory/data/`. Инструментов фабрики ещё нет (папки `factory/tools/` нет). Построен каркас форджа — правила и инструменты, которыми фабрику строят. Состояние каждой карточки — в `forge/worklist.yaml`. Всё ниже, кроме страниц и данных, — то, что говорит спека.
```

f2 section 1, the definition (F3 (a)). OLD: the whole line beginning ``Фабрика берёт задачу на тестирование (историю, баг, просьбу) и ведёт её по стадиям`` (one line). NEW (7 lines; lines 1-3 copied by bytes from the audit):
```text
> Лёгкая тестовая фабрика помогает агенту качественно выполнять задачи тестирования. Страницы ремесла передают опыт тестировщиков и дают способы самопроверки. Знания проекта помогают применять этот опыт в конкретных условиях. Общие правила безопасности действуют на любом пути.
>
> В свободном запросе агент сам собирает последовательность действий и при необходимости опирается на собственный опыт. Для повторяющихся задач команда может закрепить проверенный путь в скилле. Если среда не умеет запустить его автоматически, агент ведёт тот же флоу сам.

Это рабочее определение из аудита 12.12.2026 (`forge/specs/reports/20261212-audit-light-qa-factory.md`, раздел 1), взятое дословно по вашему слову W-524PKP. Его дом — этот раздел: BOOT и README ссылаются сюда и его не пересказывают.

Флоу — закреплённый путь из кубиков фабрики, например маршрут истории (раздел 3), — добавляет к работе агента три вещи:
```
Items 1-3 below it stay byte-identical.

f3 section 1, item 4 leaves the flow list. OLD: the whole line ``4. **Человека — про намерение.** Спрашивают один раз, простыми словами, и только после того, как агент сам попробовал найти ответ.`` NEW (2 lines: an empty line, then the paragraph):
```text

Внутри стадии агент работает свободно, как работал бы один агент с одним промптом. На любом пути человека спрашивают про намерение: один раз, простыми словами, и только после того, как агент сам попробовал найти ответ.
```
The "Мерило" paragraph after it stays byte-identical.

f4 section 2 on two axes. Anchored block, 9 lines: first ``## 2. Три способа работы``, last ``**Свободный запрос** — человек просит что-то напрямую, и ни один маршрут к просьбе не подходит: агент делает её со знаниями фабрики, списка стадий нет.`` NEW:
```text
## 2. Кто выбирает путь и кто ведёт флоу

Две оси, и их не смешивают (аудит, раздел 2).

**Кто выбирает путь — человек.** Он запускает скилл флоу или пишет в чат. Просьба в чате — **свободный запрос**, основной режим фабрики (принцип P32): агент сам собирает последовательность действий под цель и объём просьбы, открывает применимые страницы ремесла и знания проекта, а где страницы нет — опирается на свой опыт; списка стадий нет. Подходящий флоу агент запускает из чата, только если цель и объём просьбы совпадают со всем флоу: просьба о части работы сохраняет свой объём, а слово «баг» в запросе само по себе не повод пройти весь маршрут.

**Кто ведёт выбранный флоу — код или агент.** Штатно стадии запускает код фабрики: свежий контекст, ворота, критик, остановки для человека. Если среда не умеет запустить флоу автоматически, его ведёт сам агент по тем же стадиям и проверкам — это **агентский путь** (подробно ниже): запасной способ запуска того же флоу, а не свободный запрос (ваше слово W-523PKP; картинка `visual/6-autopilot-off.png`).

| Вход | Кто выбрал путь | Кто задаёт последовательность | Кто ведёт переходы |
|---|---|---|---|
| Свободный запрос в чате | человек — просьбой в чате | агент, под цель и объём просьбы | агент |
| Флоу, штатный запуск | человек — скиллом; или агент из чата, когда цель и объём совпадают со всем флоу | маршрут флоу (строка данных) | код фабрики |
| Тот же флоу, агентский путь | так же | тот же маршрут | агент, по тем же стадиям и проверкам; недоступные гарантии среды названы |

Флоу сейчас два: `story` — обычная история (шесть стадий 1–6, ворота, остановки; раздел 3) и `onboarding` — знакомство с проектом: фабрика читает проект сама и задаёт не больше десяти вопросов одним сообщением (одна стадия `onboard`).
```
The paragraphs after it (the agent-led path with W-403JGZ, the example, the data rows, the build order) stay byte-identical, except the agent-led path paragraph's head (f5).

f5 the agent-led path paragraph's head (review F-8). OLD ``**Агентский путь** — запрос подходит к маршруту (например, к истории), но`` NEW ``**Агентский путь** — флоу выбран (скиллом или из чата, см. выше), но``. The rest of the paragraph stays byte-identical; the pointer spec's quoted phrase is untouched.

### visual/README.md

v1 the definition's link (review F-7). OLD: the whole line beginning ``Фабрика — набор кубиков для агента: страницы ремесла и знание о проекте`` (one line). NEW: that line byte-identical, then an empty line, then:
```text
Определение фабрики — в [forge/FACTORY.md, раздел 1](../forge/FACTORY.md).
```

### factory/RULES.md

q1 the outside-a-flow answer (F5 (a)), inside the "Every factory node" line; the sentence after it stays byte-identical; ASCII only. OLD:
```text
`free agent:` once per node: would the factory do this worse than a free agent with the same rights and tools -- a yes is not accepted.
```
NEW:
```text
`free agent:` once per node: would the factory do this worse than a free agent with the same rights and tools -- a yes is not accepted -- and what the node gives an agent outside a flow (a free request, no stages): a mechanism only one route needs limits its demands to that route, and a shared safety mechanism is shown working on a path with no stages.
```

q2 the agent-led path is a flow's (F6 (a)). OLD ``A missing route or launch profile leaves an agent-led path.`` NEW ``A missing route row or launch profile leaves the agent-led path of the chosen flow (the same stages and checks, led by the agent), never a free request; a request in chat stays a free request unless its goal and scope match a whole flow.``

## 3. Bytes (BOOT ceiling)

- BOOT now: 4815 of 5120 (Lead's fact: `python -B forge/tools/size_ratchet.py`, row boot_page).
- This spec: b1 +92, b2 +9, b3 +148 = +249 -> 5064, 56 B left (estimate, not verified: hand-counted ASCII; the builder's `wc -c` decides).
- rules_coordinator (COORDINATOR + BOOT, ceiling 60928): last reading found 60407 (logs/journal/9cc6dd3e-6258-523c-88b4-c141ac442e55.jsonl, a past run, date not read); +249 -> about 60656 if COORDINATOR has not grown (estimate, not verified; the Lead runs `python -B forge/tools/size_ratchet.py`).
- The definition verbatim in BOOT (F1 (b)/(c)): about 1014 B (hand count: 467 Cyrillic letters at 2 B, 78 ASCII bytes, 2 newlines; estimate, not verified; the Lead runs `python -B -c "t=open('forge/specs/reports/20261212-audit-light-qa-factory.md',encoding='utf-8').read().split(chr(10));print(sum(len(l[2:].encode())+1 for l in t if l.startswith('> ') and ('фабрика помогает' in l or 'свободном запросе агент' in l)))"`) -> about 5829 without this spec's lines, 5986 with b2 and b3: about 710-870 B over 5120, and about 490-650 B over rules_coordinator's estimated room of about 521 B.

## E. Acceptance keys (witness)

td-1/witness.py: `present` case-insensitive, `gone` exact, `absent_re` regex; factory/ files refused on a byte > 0x7F or a CR. visual/README.md gains only v1's link; its other keys guard the sibling. Under F3 (b) the b2 keys and the FACTORY "три вещи" key drop; under F4 (b) the README worklist key drops.

```json
{
"forge/FACTORY.md": {
"present": [
"> Лёгкая тестовая фабрика помогает агенту качественно выполнять задачи тестирования. Страницы ремесла передают опыт тестировщиков и дают способы самопроверки. Знания проекта помогают применять этот опыт в конкретных условиях. Общие правила безопасности действуют на любом пути.",
"> В свободном запросе агент сам собирает последовательность действий и при необходимости опирается на собственный опыт. Для повторяющихся задач команда может закрепить проверенный путь в скилле. Если среда не умеет запустить его автоматически, агент ведёт тот же флоу сам.",
"взятое дословно по вашему слову W-524PKP. Его дом — этот раздел",
"добавляет к работе агента три вещи:",
"1. **Стадии со свежим контекстом.**",
"На любом пути человека спрашивают про намерение",
"Мерило — свободный агент с одним промптом",
"## 2. Кто выбирает путь и кто ведёт флоу",
"**Кто выбирает путь — человек.**",
"основной режим фабрики (принцип P32)",
"**Кто ведёт выбранный флоу — код или агент.**",
"запасной способ запуска того же флоу, а не свободный запрос",
"| Вход | Кто выбрал путь | Кто задаёт последовательность | Кто ведёт переходы |",
"Агентский путь, но почему без этапов и критика?",
"**Агентский путь** — флоу выбран (скиллом или из чата, см. выше), но",
"Инструментов фабрики ещё нет"
],
"gone": ["## 2. Три способа работы", "Фабрика берёт задачу на тестирование", "Фабрика добавляет к этому четыре вещи", "4. **Человека — про намерение.**", "**Состояние на сегодня.**", "папки `factory/craft/` нет", "| `none` — без запуска стадий фабрикой |", "и ни один маршрут к просьбе не подходит", "запрос подходит к маршруту (например, к истории)"]
},
"forge/BOOT.md": {
"present": [
"We build the light test factory, set out in nine provisions below; what it is, in the words the owner chose, has one home: [FACTORY.md section 1](FACTORY.md)",
"1. A flow's work goes in stages: each has a fresh context",
"is the factory here not worse than the free agent, and what does it give an agent outside a flow"
],
"gone": ["1. Work goes in stages", "otherwise, and is the factory here"],
"absent_re": ["[А-яЁё]", "(?<![\\w-])[WD]-[1-9]"]
},
"README.md": {
"present": [
"Status: the plan is approved and the factory is being built.",
"craft pages in [factory/craft](factory/craft)",
"there is no factory/tools folder",
"what it is stands in one home, in the words the owner chose (Russian): [forge/FACTORY.md, section 1](forge/FACTORY.md)",
"The main idea in pictures: [visual](visual/README.md).",
"lives in one place, [forge/worklist.yaml](forge/worklist.yaml)"
],
"gone": ["The light factory itself is not built yet.", "(not built yet)", "project knowledge tells it how to test here", "| Phase | What | State |", "| not started |"],
"absent_re": ["помогает агенту качественно", "(?i)not built yet"]
},
"factory/RULES.md": {
"present": [
"-- a yes is not accepted -- and what the node gives an agent outside a flow (a free request, no stages): a mechanism only one route needs limits its demands to that route, and a shared safety mechanism is shown working on a path with no stages.",
"A missing route row or launch profile leaves the agent-led path of the chosen flow (the same stages and checks, led by the agent), never a free request; a request in chat stays a free request unless its goal and scope match a whole flow."
],
"gone": ["A missing route or launch profile leaves an agent-led path."]
},
"visual/README.md": {
"present": ["Это запасной способ запуска флоу, а не свободный запрос", "Определение фабрики — в [forge/FACTORY.md, раздел 1](../forge/FACTORY.md)."],
"absent_re": ["помогает агенту качественно"]
}
}
```

## Readers

The Lead's list: "forge/specs/20261212-definition-and-mechanism-question-spec.md: 0 outside owns" -> answered: none. The files N1 changes have readers of their own (Grep, trail):
- forge/BOOT.md -> forge/hooks/session_start.py prints it whole at every start: unchanged (5064 B, estimate). words.py boot_findings (no W/D id on a BOOT line, exempt lines once, `(plan x)` resolves): unchanged, b1-b3 carry no id -> DoD words check. rule_cuts.py (forge/rule-cuts.json files): b2, b3 change rule lines -> DoD. size_ratchet.py rows boot_page, rules_coordinator -> DoD. refs.json path_scan: b1 names FACTORY.md, which exists (BOOT already links it) -> DoD refs check. carriers.json and the session-handoff skill (the state line; every file BOOT names exists): unchanged, the state line is untouched. CLAUDE.md, COORDINATOR.md, architect.md, .codex/agents/architect.toml, boot-diet skill, calibration.md 33(h): unchanged. forge/tests/* (test_hooks, test_words, test_rule_cuts, test_seeded, test_start_tools, test_token_tools): fixtures, never the real file: unchanged.
- forge/FACTORY.md -> words.py factory_design_findings (every W/D id exists and is live): new ids W-524PKP, W-523PKP are records of kind word -> DoD words check. session_start.py (names the path), CLAUDE.md, COORDINATOR.md (via BOOT's link), forge/worklist-rows.yaml (`source: FACTORY.md`, a name): unchanged. The free-path spec N4 (the Lead's edit of section 2): changes in that stream, after N1 (F2). The pointer spec's reader line (part3b -> FACTORY agent-led path "те же стадии, страницы ремесла и шаг критика"): that paragraph is kept byte-identical, still true. forge/specs/recon/20261211-t-10111PKP-nfr-pages-recon.md names the old heading "## 2. Три способа работы": a record, unchanged.
- README.md -> no code reader (forge/tests/test_refs.py holds the name in a fixture string only): unchanged; humans.
- factory/RULES.md -> builder.md (reads it whole), critic.md and designer.md (the `free agent:` answer "as factory/RULES.md asks"), COORDINATOR.md (the same pointer, Package changes), PRINCIPLES.md P31 (points to "Every form of the factory is a default"), idea-goal skill: unchanged, they point to the line and pick up q1. dispatch.py (a list of rule paths): unchanged. rule_cuts.py -> DoD. words.py rule_files (W/D scope): q1, q2 add no id -> unchanged. C1-2 ASCII -> witness. The free-path spec's reader line "factory/RULES.md 'A missing route or launch profile leaves an agent-led path': unchanged, still true" becomes stale after q2: changes in that spec's next revision (a reader judgment, no write conflict).
- visual/README.md (v1) -> README.md's pictures link (a name, unchanged); no code reader (Grep `visual/README` case-insensitive over the repo less logs, forge/specs, forge/archive: 1 hit, README.md, which is the positive control); humans.
- README.md r1 and FACTORY f1 "no factory/tools" sentences -> the node that creates factory/tools owns both "no factory/tools" sentences: changes in that node's stream.
Blind spots (critic.md readers-search line): Grep `BOOT\.md|FACTORY\.md|README\.md|RULES\.md`, case-insensitive, over dispatch.py::READER_ROOTS less RECORDS (forge/ less forge/specs/, owner-words.yaml, worklist.yaml, and less forge/archive/ as history; .claude/, factory/, measure/tools/, .github/, CLAUDE.md, AGENTS.md; .codex/ added): 96 hits in 22 files under forge/ and 16 hits in 10 files elsewhere (positive control: BOOT.md's own 2 hits). Every hit file is answered above; measure/tools/, .github/ and AGENTS.md hold none.

## Forks (questions, with a recommendation)

- F1 the owner's answer names BOOT. W-524PKP chose option (а) whose text reads "Да, как есть, в BOOT «What we build» и FACTORY § 1" (carrier: forge/owner-words.yaml W-524PKP; plan, owner's answers). (a) The Lead's ruling: the Russian text once, verbatim, in FACTORY section 1; BOOT's "We build" line links it in English (b1, +92 B -> 5064 of 5120). It departs from the literal "в BOOT", so the Lead asks the owner to confirm. [recommended: one home per rule; cost: no session sees the definition at start (session_start prints BOOT, not FACTORY); still 136 B over rules_coordinator (F-1)] (b) Verbatim in BOOT too: about +1014 B -> about 5986 with b2, b3 (about 870 B over 5120), a `ratchet-raise: budgets.json boot_page -- <W-n>` and a rules_coordinator raise on the owner's word, a second copy of the definition, Cyrillic in an English page. (c) The definition's home moves to BOOT and FACTORY links it: the same bytes as (b), one home kept, the owner-facing Russian document loses its own first section. Cost of covering both literally: (b).
- F2 two writers of FACTORY section 2. The free-path spec's N4 (the Lead) adds the free request's entry and path line to section 2. (a) N1 lands first; N4 writes its sentences into the new "Кто выбирает путь" paragraph. [recommended: plan item 10 is "P0, first after this plan"; N4 is not yet written as OLD/NEW] (b) N4 first; f4's anchors are re-grepped after it and the free-request paragraph absorbs N4's sentences. (c) N4 folded into f4 now: not possible, N4 waits on its spec's acceptance.
- F3 the stage statements under the definition. (a) Scope them to a flow: BOOT provision 1 "A flow's work goes in stages" (b2, +9 B); FACTORY section 1's list becomes what a flow adds (three items), the person-about-intent item moves out as true on any path (f2, f3). [recommended: otherwise both pages say "the factory is stages" right under a definition that says the free request has none] (b) Leave both: b2 and f3 drop, f2 keeps "Фабрика добавляет к этому четыре вещи" after the definition (a contradiction the reader resolves).
- F4 README phases table. (a) The State column goes; one line points to forge/worklist.yaml, the one home of state (BOOT's state line does the same). [recommended: "phase 2 not started" is false (15 pages of cards C2-2..C2-5 exist), and the other rows would need the work list read card by card] (b) Rewrite each row's state from the work list now: the builder reads every C0-C4 card's state; it goes stale again.
- F5 where the outside-a-flow question lives in RULES. (a) Inside the `free agent:` answer (q1): no new label; critic.md, designer.md, COORDINATOR point to the line and pick it up unchanged. [recommended: one road, no reader change] (b) A third label `outside a flow:`: critic.md, designer.md, COORDINATOR and every in-flight factory spec change (another zone: rules_worker and rules_coordinator ceilings), a node of its own with an executor.
- F6 RULES "A missing route or launch profile leaves an agent-led path" (Writing factory code). The free-path spec read it "still true"; read as "a request no route fits" it calls a free request agent-led, against W-523PKP. (a) Reword (q2): a missing route row or profile leaves the chosen flow's agent-led path; a request no flow fits is a free request. [recommended: the sibling of item 10 in the same file] (b) Leave it.

## Small choices closed

- c1 b1 edits BOOT's existing "We build" line instead of adding one: fewer bytes, the line already says what we build; its link is the plain file plus "section 1" (ASCII, as BOOT's other FACTORY link), no Cyrillic anchor.
- c2 The definition stays a quoted block, copied by bytes from the audit, followed by a carrier line naming the audit and W-524PKP.
- c3 README's pictures line keeps the link and drops its clause: it restated part of the definition.
- c5 FACTORY section 2's heading changes to name the two axes; only a record names the old heading. The agent-led path paragraph (with W-403JGZ; only its head changes, f5), the example, the data-row and the build-order paragraphs stay byte-identical.
- c6 Specs already in flight are not re-opened for the q1 part; it applies at their next gate.
- c7 BOOT's "Six stages and where the person stands" stays as it is (its heading already scopes it to the story flow; 56 B of room left).

## Trail

Read: the dispatch's given files (the plan; the audit sections 1-2; owner-words W-521PKP..W-524PKP; README; BOOT; FACTORY head and sections 1-2; factory/RULES.md whole; PRINCIPLES P31, P32; visual/README.md; budgets.json). Also: forge/tools/words.py (boot_line, boot_findings, factory_design_findings, rule_files), forge/tools/rule_cuts.py docstring, forge/rule-cuts.json, forge/refs.json path_scan, dispatch.py READER_ROOTS/RECORDS, td-1/witness.py, the pointer spec's E section, the free-path spec's section 1 and its FACTORY/RULES lines, the frame spec's axis lines, FACTORY "агентск" lines, AGENTS.md, critic.md and designer.md `free agent:` lines.
Measured (Grep/Glob, no shell):
- OLD anchors, each 1 hit: README 3, 7, 9, 12, 46, 52; BOOT 5, 21, 37; FACTORY 5, 15, 20, 24, 32; RULES 75, 84 (`-o`).
- Definition copies: Grep `помогает агенту качественно|ведёт тот же флоу сам` over the repo less logs: hits only in the audit (positive control: those 2 hits).
- factory/ by Glob: 15 files in factory/craft, factory/data holds craft-pages.yaml and secret-patterns.yaml, no factory/tools (positive control: factory/RULES.md and factory/data found); agrees with the Lead's facts.
- visual/6-autopilot-off.png exists (Glob).
- Readers grep: see Readers.
- rules_coordinator past readings: Grep `rules_coordinator: [0-9]+` (latest seen 60407, a record).
Estimates: BOOT bytes after (section 3), the definition's bytes, rules_coordinator now: `estimate, not verified`, commands given.
