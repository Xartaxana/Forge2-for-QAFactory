# Spec: the factory's definition in FACTORY and BOOT, the two axes, and the question to every mechanism (t-10166PKP, r2)

## Revision r2

r2 (t-10181PKP; W-525PKP, rulings "F1 re-ruled"): F-1 under F1 (b) -> b1 quotes the definition in BOOT, g1, g2 raise boot_page and rules_coordinator (measured + 128, `ratchet-raise` lines), byte check Q, E keys -> s1, s2, s3, E, Readers; F1 ruled (b), f2's carrier line and README r2 drop "one home", F7 NEW -> s2, Forks, c1, c8; stale "5064" -> s1, s3, Readers, c7; F6 "no flow fits" -> Forks; "2 data files" -> Trail. Section 1 touched: the file is whole; f2 no longer reprints the audit lines.

## Revision r1

r1 (t-10176PKP; the review file): F-2 r1, f1, DoD bullet 3, c4 dropped; F-3 q2; F-4 b3; F-5 `free agent:`; F-6 F1 (a); F-7 v1; F-8 f5.

Intent: audit fixes plan forge/specs/20261212-audit-fixes-plan.md items 10 and 11 (phase C); the owner's answers W-524PKP ("1 а": the audit's working definition verbatim, section 1 of forge/specs/reports/20261212-audit-light-qa-factory.md) and W-525PKP ("Вариант б": verbatim in BOOT too, the BOOT and rules_coordinator ceilings raised by about 1 KB); W-523PKP (the agent-led path is the flow's fallback launch, not a free request); P32 (the free request is the main mode). Form of E keys reused from forge/specs/20261211-stage-task-pointer-spec.md (td-1/witness.py). English except the NEW texts of forge/FACTORY.md (owner-facing, Russian) and the quoted definition in BOOT, LF.

designer: this file (r2, for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (a designer spec of forge and factory document texts, no card carry).

## 1. Scope, nodes, invariants, variety

Goal. One meaning of "what the factory is" across the main documents: the audit's definition, Russian, verbatim, in forge/FACTORY.md section 1 and, on the owner's word W-525PKP, the same bytes at the head of BOOT's What we build, so every session sees it at start (session_start prints BOOT). README links FACTORY with one English line and restates nothing. FACTORY section 2 is restated on two axes: who picks the path (the person: a skill, or chat) and who leads a chosen flow (code, or the agent as the fallback); the free request stands apart from the flow fallback. README and the FACTORY head say what is true now. Every factory node also answers what it gives an agent outside a flow (BOOT "Every node answers" line, factory/RULES.md `free agent:` answer).

Nodes (paths from /home/user/Forge2-for-QAFactory):
- N1 texts (builder). owns: README.md (pairs r1-r4), forge/BOOT.md (b1-b3), forge/FACTORY.md (f1-f5: the head status paragraph, section 1, section 2 from its heading through the free-request paragraph, the agent-led path paragraph's head), factory/RULES.md (q1, q2), visual/README.md (v1), forge/budgets.json (g1, g2), and its commit message (the two `ratchet-raise` lines). Lands BEFORE the free-path spec's N4 (forge/specs/20261212-free-path-blocks-spec.md, the Lead's edit of FACTORY section 2) -- fork F2.
- N2 witness: /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py unchanged, `python3 -I <witness.py> <root> forge/specs/20261212-definition-and-mechanism-question-spec.md`; no second reader.

DoD (N1):
- Before the edit, each OLD (or each anchor of an anchored block) counts 1 by `str.count` over the file read as UTF-8 (`python -B -c "import sys;print(open(sys.argv[1],encoding='utf-8').read().count(sys.argv[2]))" <file> "<OLD>"`); after, 0 -- except b1 and v1, whose NEW contains the OLD (it stays 1). A miss returns the node, never a guess.
- The two definition lines in f2 and in b1 are COPIED BY BYTES from the audit file (the lines starting `> Лёгкая` and `> В свободном запросе`, and the `>` line between them), never retyped. Byte check (Q): `python -B -c "import sys;a=open(sys.argv[1],encoding='utf-8').read();i=a.index('> Лёгкая');q=a[i:a.index('флоу сам.',i)+9];print([q in open(f,encoding='utf-8').read() for f in sys.argv[2:]])" forge/specs/reports/20261212-audit-light-qa-factory.md forge/FACTORY.md forge/BOOT.md` prints `[True, True]`.
- r1 and f1 values (no factory/tools folder) are measured on the build day: `ls factory/tools`; when they differ from the NEW text below, the measured values are written and the report says so.
- Witness PASS on E (factory/RULES.md stays ASCII, no CR).
- Before N1, `python -B forge/tools/size_ratchet.py` has boot_page and rules_coordinator green, else the node returns (the raise covers this spec's bytes only). After b1-b3, g1 and g2 set each ceiling to the row's size that command prints + 128 (estimate, not verified: 6104, 62209; section 3); the commit message carries `ratchet-raise: budgets.json boot_page -- W-525PKP` and `ratchet-raise: budgets.json rules_coordinator -- W-525PKP` (ratchets.py RAISE_RE; the id is of kind word). Then `python -B forge/tools/size_ratchet.py --base <commit before N1>` green, both rows in the report (ceiling - value = 128). No line is cut to fit (boot-diet skill).
- `python -B forge/tools/words.py check` green (no W/D id on a BOOT line; every id in FACTORY exists and is live).
- `python -B forge/tools/rule_cuts.py --base <commit before N1>` green, or the commit carries `rule-reworded: "<old gist>" -- "<new gist>"` for b2, b3 or q2 as it prints.
- `python -B forge/tools/refs.py check` green.
- `git diff --stat` shows only the six N1 files; `wc -c forge/BOOT.md` before and after in the report; the report walks factory/RULES.md headings touched (Universality across projects; Writing factory code) as RULES Changing the factory asks.

test: (strongest first) td-1/witness.py over E | expected from: this spec E; byte check Q (DoD bullet 2) | the audit's section 1; `python -B forge/tools/size_ratchet.py --base <commit before N1>` | budgets.json rows after g1, g2 (uncommitted, the raise judgement stays red until a commit carries the two lines); `python -B forge/tools/words.py check` | words.py boot_findings, factory_design_findings; `python -B forge/tools/rule_cuts.py` | forge/rule-cuts.json; `python -B forge/tools/refs.py check` | refs.json path_scan. No pytest: texts only.

Invariants touched (frame section 1, factory/RULES.md, BOOT) -> how kept -> change check:
- BOOT provision 2 "one home per rule" and calibration.md reading 33(h) (a rule restated outside its home) -> the definition stands verbatim in FACTORY section 1 and BOOT What we build, a copy the owner chose (W-525PKP, carrier forge/owner-words.yaml: "Вариант б."); FACTORY's carrier line binds a change to both (F7); README, RULES, visual/README.md carry none -> E present and Q on the two, `absent_re` on the three and on BOOT's Cyrillic outside the quote.
- factory/RULES.md Universality across projects, the "Every factory node" line -> still two labelled answers; the `free agent:` answer gains the outside-a-flow part (F5 (a)) -> E present; critic.md, designer.md and COORDINATOR point to this line and are unchanged.
- factory/RULES.md Writing factory code, "A missing route or launch profile leaves an agent-led path" -> reworded to the meaning of W-523PKP (q2) -> E present/gone; rule_cuts green or `rule-reworded`.
- Frame section 1 axis 8 (no runner -> agent-led path, the route's stages by the agent's discipline) -> unchanged and still true: it is the flow fallback.
- P31 one road -> one link form (a plain link to the file and its section number), one answer label set; the BOOT copy is the owner's word beside its carrier (above), not a second road; P32 -> the definition and section 2 put the free request first.
- BOOT and rules_coordinator ceilings (budgets.json) -> raised by g1, g2 to the measured size + 128 on W-525PKP, the raise lines in N1's commit (boot-diet skill, The order of moves); no rule line cut -> DoD size_ratchet. RULES ASCII (CLAUDE.md, C1-2) -> witness byte check.

Checks added or altered (owner, class): the `free agent:` answer's outside-a-flow part (judgment: the critic on a plan or diff gate, accepted by the Lead; judgment, P27); the boot_page and rules_coordinator ceilings (data: size_ratchet.py; shape; raised on intent, W-525PKP); E keys (data; presence, xref). No code check is added.

Direction of error. The `free agent:` answer takes a more consequential role (a critic blocks on a missing answer, critic.md). It errs toward MORE returns: a factory node that answers only the old half is returned for the outside-a-flow part; it never lets a route-only demand reach every path silently. Adversarial inputs: a gate of the story route -> "gives nothing outside a flow; demands only on route `story`" passes; a hook on every write -> must say what it gives a free request and that it works with no stages; a craft page -> "the page itself, read on its action"; a node that claims "no demand outside a flow" while its check reads a stage list -> the critic reads the check (judgment), no code verdict; a spec already in flight with the old answer form -> returned only at its next gate, never re-opened for this alone (small choice c6).

Variety walk (frame section 1). Axes 1-9, 11-13: variety: none -- the spec changes builder and owner documents; no project shape is read, fixed or narrowed. Axis 10 (person-doc language; package text English): FACTORY stays Russian (owner-facing forge document); BOOT stays English but for the owner's quoted definition (W-525PKP); README's English part and RULES stay English; RULES ASCII is checked by the witness. Nothing narrows.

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
- **The light factory** -- the QA factory rebuilt; what it is stands in the words the owner chose (Russian) in [forge/FACTORY.md, section 1](forge/FACTORY.md).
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

b1 the definition verbatim (F1 (b), W-525PKP). OLD ``We build the light test factory, set out in nine provisions below`` (one line). NEW (5 lines): lines 1-3 of f2's NEW (the audit's three lines, copied by bytes, DoD bullet 2), an empty line, then:
```text
We build the light test factory, set out in nine provisions below; what it is: the owner's words above, verbatim as in [FACTORY.md section 1](FACTORY.md)
```
(+1109 B: the quote 1020, the empty line 1, the suffix 88; estimate, not verified). The quote stands right under the heading's empty line; the empty line after it ends the quote in Markdown.

b2 provision 1 scoped to a flow (F3 (a)). OLD ``1. Work goes in stages: `` NEW ``1. A flow's work goes in stages: `` (the rest of the line byte-identical; +9 B).

b3 the mechanism question (item 11). OLD ``Every node answers: what if the project does it otherwise, and is the factory here not worse than the free agent`` NEW ``Every node answers: what if the project does it otherwise, is the factory here not worse than the free agent, and what does it give an agent outside a flow`` (+43 B).

### forge/FACTORY.md

f1 the head status. OLD: the whole line beginning ``**Состояние на сегодня.** Это проект, а не построенная фабрика`` (one line). NEW (one line):
```text
**Состояние.** Фабрика строится: страницы ремесла (страница ремесла — инструкция агенту: как делать работу и по чему её проверят, BOOT, положение 2) появляются в `factory/craft/`, их указатель и другие данные — в `factory/data/`. Инструментов фабрики ещё нет (папки `factory/tools/` нет). Построен каркас форджа — правила и инструменты, которыми фабрику строят. Состояние каждой карточки — в `forge/worklist.yaml`. Всё ниже, кроме страниц и данных, — то, что говорит спека.
```

f2 section 1, the definition (F3 (a)). OLD: the whole line beginning ``Фабрика берёт задачу на тестирование (историю, баг, просьбу) и ведёт её по стадиям`` (one line). NEW (7 lines): lines 1-3 are the audit's three lines (its section 1: `> Лёгкая ...`, `>`, `> В свободном запросе ...`), copied by bytes (DoD bullet 2), not reprinted here; lines 4-7:
```text

Это рабочее определение из аудита 12.12.2026 (`forge/specs/reports/20261212-audit-light-qa-factory.md`, раздел 1), взятое дословно по вашему слову W-524PKP. Тот же текст дословно стоит в начале BOOT (ваше слово W-525PKP); меняют его только вашим словом и в обоих местах сразу. README ссылается сюда и его не пересказывает.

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

### forge/budgets.json

g1, g2 (F1 (b), W-525PKP). OLDs ``"ceiling": 5120}`` (row boot_page) and ``"ceiling": 60928}`` (row rules_coordinator). NEW: each number replaced by its row's size after b1-b3 + 128 (DoD bullet 5; estimate, not verified: 6104, 62209). Unit and paths stay (a change is "scan narrowed", size_ratchet.py `raised`).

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

## 3. Bytes (BOOT and rules_coordinator ceilings)

- Now (Lead's facts, 12.12.2026): `python -B forge/tools/size_ratchet.py` -> boot_page 4815 of 5120, rules_coordinator 60920 of 60928 (8 B room); `wc -c` -> BOOT 4815, COORDINATOR 56105.
- The definition: 1014 B (Lead's fact, by `python -B -c "t=open('forge/specs/reports/20261212-audit-light-qa-factory.md',encoding='utf-8').read().split(chr(10));print(sum(len(l[2:].encode())+1 for l in t if l.startswith('> ') and ('фабрика помогает' in l or 'свободном запросе агент' in l)))"`); quoted, with two `> ` prefixes and the `>` line: 1020 (estimate, not verified).
- This spec on BOOT: b1 +1109, b2 +9, b3 +43 = +1161 -> BOOT 5976, rules_coordinator 62081 (estimate, not verified; the builder's run decides).
- Ceilings (g1, g2), measured + 128: boot_page 5120 -> 6104 (+984), rules_coordinator 60928 -> 62209 (+1281: 1153 B past the 8 B room, then the margin) (estimate, not verified). W-525PKP was asked as "raising ... by about 1 KB"; rules_coordinator passes 1 KB by its margin.

## E. Acceptance keys (witness)

td-1/witness.py: `present` case-insensitive, `gone` exact, `absent_re` regex; factory/ files refused on a byte > 0x7F or a CR. visual/README.md gains only v1's link; its other keys guard the sibling. Under F3 (b) the b2 keys and the FACTORY "три вещи" key drop; under F4 (b) the README worklist key drops. The definition keys are its head, its joint and its tail (byte check Q proves the whole); BOOT's Cyrillic is refused outside lines starting `>`. The budgets.json keys pin no number (DoD bullet 5).

```json
{
"forge/FACTORY.md": {
"present": [
"> Лёгкая тестовая фабрика помогает агенту качественно",
"действуют на любом пути.\n>\n> В свободном запросе агент",
"агент ведёт тот же флоу сам.",
"взятое дословно по вашему слову W-524PKP. Тот же текст дословно стоит в начале BOOT (ваше слово W-525PKP)",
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
"> Лёгкая тестовая фабрика помогает агенту качественно",
"действуют на любом пути.\n>\n> В свободном запросе агент",
"агент ведёт тот же флоу сам.\n\nWe build",
"We build the light test factory, set out in nine provisions below; what it is: the owner's words above, verbatim as in [FACTORY.md section 1](FACTORY.md)",
"1. A flow's work goes in stages: each has a fresh context",
"is the factory here not worse than the free agent, and what does it give an agent outside a flow"
],
"gone": ["1. Work goes in stages", "otherwise, and is the factory here"],
"absent_re": ["(?m)^(?!>).*[А-яЁё]", "(?<![\\w-])[WD]-[1-9]"]
},
"forge/budgets.json": {
"present": ["\"boot_page\": {\"unit\": \"bytes\", \"paths\": [\"forge/BOOT.md\"], \"ceiling\": ", "\"paths\": [\"forge/COORDINATOR.md\", \"forge/BOOT.md\"], \"ceiling\": "],
"gone": ["\"ceiling\": 5120}", "\"ceiling\": 60928}"]
},
"README.md": {
"present": [
"Status: the plan is approved and the factory is being built.",
"craft pages in [factory/craft](factory/craft)",
"there is no factory/tools folder",
"what it is stands in the words the owner chose (Russian) in [forge/FACTORY.md, section 1](forge/FACTORY.md)",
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
- forge/BOOT.md -> forge/hooks/session_start.py prints it whole (boot_block decodes UTF-8; enc/emit write UTF-8 bytes, no code page; a valid BOOT is never cut; CAP 9500 B): code unchanged; +1161 B (estimate) less room for the facts, which `fit` cuts first -- the Lead reads the next start text for `[cut:` (outside this role's tools). words.py boot_findings/boot_line (no W/D id, `(plan x)`, no `phase <n>:`/`state:` head): b1-b3 carry none -> DoD words check. calibration.md 33(h): the BOOT copy is the owner's choice, named in FACTORY's carrier line. rule_cuts.py (forge/rule-cuts.json files): b2, b3 change rule lines -> DoD. size_ratchet.py rows boot_page, rules_coordinator -> DoD. refs.json path_scan: b1 names FACTORY.md, which exists (BOOT already links it) -> DoD refs check. carriers.json and the session-handoff skill (the state line; every file BOOT names exists): unchanged, the state line is untouched. CLAUDE.md, COORDINATOR.md, architect.md, .codex/agents/architect.toml, boot-diet skill, calibration.md 33(h): unchanged. forge/tests/* (test_hooks, test_words, test_rule_cuts, test_seeded, test_start_tools, test_token_tools): fixtures, never the real file: unchanged.
- forge/FACTORY.md -> words.py factory_design_findings (every W/D id exists and is live): new ids W-524PKP, W-525PKP, W-523PKP are live records of kind word -> DoD words check. session_start.py (names the path), CLAUDE.md, COORDINATOR.md (via BOOT's link), forge/worklist-rows.yaml (`source: FACTORY.md`, a name): unchanged. The free-path spec N4 (the Lead's edit of section 2): changes in that stream, after N1 (F2). The pointer spec's reader line (part3b -> FACTORY agent-led path "те же стадии, страницы ремесла и шаг критика"): that paragraph is kept byte-identical, still true. forge/specs/recon/20261211-t-10111PKP-nfr-pages-recon.md names the old heading "## 2. Три способа работы": a record, unchanged.
- README.md -> no code reader (forge/tests/test_refs.py holds the name in a fixture string only): unchanged; humans.
- factory/RULES.md -> builder.md (reads it whole), critic.md and designer.md (the `free agent:` answer "as factory/RULES.md asks"), COORDINATOR.md (the same pointer, Package changes), PRINCIPLES.md P31 (points to "Every form of the factory is a default"), idea-goal skill: unchanged, they point to the line and pick up q1. dispatch.py (a list of rule paths): unchanged. rule_cuts.py -> DoD. words.py rule_files (W/D scope): q1, q2 add no id -> unchanged. C1-2 ASCII -> witness. The free-path spec's reader line "factory/RULES.md 'A missing route or launch profile leaves an agent-led path': unchanged, still true" becomes stale after q2: changes in that spec's next revision (a reader judgment, no write conflict).
- visual/README.md (v1) -> README.md's pictures link (a name, unchanged); no code reader (Grep `visual/README` case-insensitive over the repo less logs, forge/specs, forge/archive: 1 hit, README.md, which is the positive control); humans.
- forge/budgets.json (g1, g2) -> size_ratchet.py (`raised` -> ratchets.py judge_raises, kind word) -> DoD bullet 5. crap_ratchet.py (crap_limit only), test_budgets.py, test_ratchets.py (own fixtures), boot-diet skill (row names only), COORDINATOR.md, FACTORY.md, factory/RULES.md, TESTING.md, mechanisms.json, worklist-rows.yaml (the file name): unchanged; owner-words.yaml, worklist.yaml, measure/: records. Grep `budgets\.json` -i, repo less logs/, forge/specs/, forge/archive/: 119 hits, 38 files (control: size_ratchet.py); Grep `5120|60928|boot_page|rules_coordinator`, also less measure/ and owner-words: budgets.json, the skill's row names, worklist.yaml records, a test name "FH-5120" -- no test pins a ceiling.
- README.md r1 and FACTORY f1 "no factory/tools" sentences -> the node that creates factory/tools owns both "no factory/tools" sentences: changes in that node's stream.
Blind spots (critic.md readers-search line): Grep `BOOT\.md|FACTORY\.md|README\.md|RULES\.md`, case-insensitive, over dispatch.py::READER_ROOTS less RECORDS (forge/ less forge/specs/, owner-words.yaml, worklist.yaml, and less forge/archive/ as history; .claude/, factory/, measure/tools/, .github/, CLAUDE.md, AGENTS.md; .codex/ added): 96 hits in 22 files under forge/ and 16 hits in 10 files elsewhere (positive control: BOOT.md's own 2 hits). Every hit file is answered above; measure/tools/, .github/ and AGENTS.md hold none. The r2 budgets.json search is the line above.

## Forks (questions, with a recommendation)

- F1 where the definition stands. RULED (b) on the owner's word W-525PKP ("Вариант б."; carrier forge/owner-words.yaml W-525PKP; rulings, "F1 re-ruled"), after W-524PKP chose option (а) whose text reads "Да, как есть, в BOOT «What we build» и FACTORY § 1". (a) Once in FACTORY section 1, BOOT links it in English (+92 B): one home; no session sees it at start (session_start prints BOOT, not FACTORY); still 136 B over rules_coordinator (F-1). (b) [ruled] Verbatim in BOOT What we build and FACTORY section 1 (b1, f2): every session sees it at start; BOOT +1161 B with b2, b3 (estimate, section 3); boot_page and rules_coordinator raised to the measured size + 128 (g1, g2) with `ratchet-raise` lines naming W-525PKP; two copies (F7); Cyrillic in BOOT, inside the quote only. (c) The home moves to BOOT, FACTORY links it: the bytes of (b), FACTORY loses its first section.
- F2 two writers of FACTORY section 2. The free-path spec's N4 (the Lead) adds the free request's entry and path line to section 2. (a) N1 lands first; N4 writes its sentences into the new "Кто выбирает путь" paragraph. [recommended: plan item 10 is "P0, first after this plan"; N4 is not yet written as OLD/NEW] (b) N4 first; f4's anchors are re-grepped after it and the free-request paragraph absorbs N4's sentences. (c) N4 folded into f4 now: not possible, N4 waits on its spec's acceptance.
- F3 the stage statements under the definition. (a) Scope them to a flow: BOOT provision 1 "A flow's work goes in stages" (b2, +9 B); FACTORY section 1's list becomes what a flow adds (three items), the person-about-intent item moves out as true on any path (f2, f3). [recommended: otherwise both pages say "the factory is stages" right under a definition that says the free request has none] (b) Leave both: b2 and f3 drop, f2 keeps "Фабрика добавляет к этому четыре вещи" after the definition (a contradiction the reader resolves).
- F4 README phases table. (a) The State column goes; one line points to forge/worklist.yaml, the one home of state (BOOT's state line does the same). [recommended: "phase 2 not started" is false (15 pages of cards C2-2..C2-5 exist), and the other rows would need the work list read card by card] (b) Rewrite each row's state from the work list now: the builder reads every C0-C4 card's state; it goes stale again.
- F5 where the outside-a-flow question lives in RULES. (a) Inside the `free agent:` answer (q1): no new label; critic.md, designer.md, COORDINATOR point to the line and pick it up unchanged. [recommended: one road, no reader change] (b) A third label `outside a flow:`: critic.md, designer.md, COORDINATOR and every in-flight factory spec change (another zone: rules_worker and rules_coordinator ceilings), a node of its own with an executor.
- F6 RULES "A missing route or launch profile leaves an agent-led path" (Writing factory code). The free-path spec read it "still true"; read as "a request no route fits" it calls a free request agent-led, against W-523PKP. (a) Reword (q2): a missing route row or profile leaves the chosen flow's agent-led path, never a free request; a request in chat stays a free request unless its goal and scope match a whole flow. [recommended: the sibling of item 10 in the same file] (b) Leave it.
- F7 the two copies after landing (from F1 (b)). (a) No code check: Q holds them equal at landing; FACTORY's carrier line binds a change to the owner's word and both places. [recommended: the text changes only on her word; a check is outside this round's non-goals; cost: a drift is caught by a reader only] (b) A check that BOOT's quote equals FACTORY section 1's (words.py, beside boot_findings): a node with owns and a test, on the Lead's word.

## Small choices closed

- c1 b1 puts the quote first under the heading and edits the existing "We build" line to name it; its link is the plain file plus "section 1" (ASCII, as BOOT's other FACTORY link); the owner's word is named in FACTORY's carrier line, since BOOT carries no W id (words.py boot_line).
- c2 The definition stays a quoted block, copied by bytes from the audit, followed by a carrier line naming the audit and W-524PKP.
- c3 README's pictures line keeps the link and drops its clause: it restated part of the definition.
- c5 FACTORY section 2's heading changes to name the two axes; only a record names the old heading. The agent-led path paragraph (with W-403JGZ; only its head changes, f5), the example, the data-row and the build-order paragraphs stay byte-identical.
- c6 Specs already in flight are not re-opened for the q1 part; it applies at their next gate.
- c7 BOOT's "Six stages and where the person stands" stays as it is (its heading already scopes it to the story flow).
- c8 Both ceilings follow one rule: the size measured after the BOOT pairs + 128 B (the most the dispatch allows), no rounding; the budgets.json E keys pin no number.

## Trail

Read: the dispatch's given files (the plan; the audit sections 1-2; owner-words W-521PKP..W-524PKP; README; BOOT; FACTORY head and sections 1-2; factory/RULES.md whole; PRINCIPLES P31, P32; visual/README.md; budgets.json). Also: forge/tools/words.py (boot_line, boot_findings, factory_design_findings, rule_files), forge/tools/rule_cuts.py docstring, forge/rule-cuts.json, forge/refs.json path_scan, dispatch.py READER_ROOTS/RECORDS, td-1/witness.py, the pointer spec's E section, the free-path spec's section 1 and its FACTORY/RULES lines, the frame spec's axis lines, FACTORY "агентск" lines, AGENTS.md, critic.md and designer.md `free agent:` lines.
Measured (Grep/Glob, no shell):
- OLD anchors, each 1 hit: README 3, 7, 9, 12, 46, 52; BOOT 5, 21, 37; FACTORY 5, 15, 20, 24, 32; RULES 75, 84 (`-o`).
- Definition copies: Grep `помогает агенту качественно|ведёт тот же флоу сам` over the repo less logs: hits only in the audit (positive control: those 2 hits).
- factory/ by Glob: factory/data holds assignments.yaml, craft-pages.yaml and secret-patterns.yaml (r2 Glob `factory/data/*`: 3 files; r0 said two, wrong, review F-2), no factory/tools (positive control: factory/RULES.md and factory/data found); no count is pinned in a NEW text.
- visual/6-autopilot-off.png exists (Glob).
- Readers grep: see Readers.
- rules_coordinator: r0 used a past journal reading (60407); r2 uses the Lead's facts (60920 now).
r2 read: the review; rulings; owner-words W-524PKP, W-525PKP (kind word; Grep `"supersedes": "W-52[345]PKP"` 0 hits, control `"supersedes": "W-` 75); budgets.json; boot-diet SKILL; BOOT; size_ratchet.py `raised`, `run`; ratchets.py RAISE_RE (`<file> <key> -- <id>`: the critic's "60928 -> 61184" form would not match); words.py boot_line; session_start.py boot_block, enc, emit, fit; witness.py (absent_re is `re.search` on the file text).
r2 measured (Grep/Glob, no shell): audit `^> |^>$` 4 hits (lines 1-3 of the definition, a later quote); `> Лёгкая` and `флоу сам.` once each (Q's anchors); g1, g2 OLD rows once each (Read).
Estimates: BOOT and rules_coordinator after, the new ceilings (section 3): `estimate, not verified`; the builder's size_ratchet run decides. Lead's facts: BOOT 4815, COORDINATOR 56105, rules_coordinator 60920, the definition 1014.
