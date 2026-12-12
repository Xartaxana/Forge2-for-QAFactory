# Review: definition and mechanism question spec (t-10166PKP r0), critic t-10174PKP

Spec: forge/specs/20261212-definition-and-mechanism-question-spec.md. Rulings: forge/specs/20261212-page-specs-lead-rulings.md (Definition spec F1-F6). Base: b0cc5164..e217e6e4. The four N1 files are unchanged between them (`git diff b0cc5164 HEAD --stat`).

## Verdict lines

- overall: blocker -- 2 blocking findings (F-1, F-2); failure_class: recon (stale journal reading of rules_coordinator; the designer had no shell)
- section 1: fit_with_fixes -- F-5
- section 2 (pairs): blocker -- F-2 blocks; F-3, F-4 fix before landing
- section 3 (bytes): blocker -- F-1
- section E: fit -- PASS on the scratch build; keys follow the F-2..F-4 replacements
- Readers: fit_with_fixes -- the free-path spec's RULES reader line and b5 sibling (F-3); no `base <sha8>` blind-spot line (non-blocking)
- F1 (a): fit_with_fixes -- one home is sound; red at HEAD too (F-1); the owner's question must carry F-6's costs
- F2 (a): fit -- N4 has no OLD/NEW yet; f4's anchors occur once
- F3 (a): fit -- the definition gives a free request no stages; b2/f2/f3 scope stages to a flow
- F4 (a): fit -- the State column was false (phase 2 "not started" with 17 pages)
- F5 (a): fit -- no reader changes; see F-5
- F6 (a): fit_with_fixes -- the reword is right, its second clause is not (F-3)
- small choices: fit_with_fixes -- c4 drops with F-2
- class completeness: walked the "what the factory is" statements in README, BOOT, FACTORY head/1/2, RULES and visual/README.md (F-7); the free-request definition in RULES and in the free-path spec (F-3); the agent-led paragraph that stays byte-identical (F-8); the BOOT/RULES mirror line (F-4)
- one road: fit -- one home, one link form, one label set once F-5 is fixed; no exclusion stays
- factory node: fit -- `project differs:` and `free agent:` are answered (F-5 moves the self-answer)
- VARIETY: fit -- walk present; nothing narrowed; no code check added
- tests: fit -- witness strongest; no pinned count key (R5); the byte-identical tail is guarded; no duplicate key
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F-3, F-4, F-7; no reader, writer or table re-implemented
- CODE QUALITY: none found: texts-only spec
- probe: none -- plan gate on a spec draft; no new behaviour in code

## Findings

F-1 (blocks; section 3, DoD bullet 5). At HEAD, rules_coordinator (COORDINATOR + BOOT) is 60920 of 60928, so 8 B of room. The spec read it as 60407. After the pairs it is `61169 bytes (ceiling 60928)`, exit 1. b2 alone (+9) turns it red. With F-4 the spec adds 144 B and the row is 61064, still 136 B over. The spec cannot pass its own DoD. Replacement for section 3 bullets 2-3:
"- rules_coordinator now: 60920 of 60928 (`python -B forge/tools/size_ratchet.py`, 12.12.2026); this spec +144 B (b1 +92, b2 +9, b3 +43) -> 61064, 136 B over. Precondition, the Lead's choice: (i) a cut of at least 136 B in forge/COORDINATOR.md, landed first in the Lead's own node, or (ii) `ratchet-raise: budgets.json rules_coordinator 60928 -> 61184 -- <W-n>` on the owner's word."
DoD bullet 5 then reads "at most 60928 after the precondition". The route is the Lead's to choose.

F-2 (blocks the edge "README claims true now"; r1, f1, DoD bullet 3, c4). The NEW texts pin "15 craft pages" and "two data files". Measured now: 17 pages and 3 data files. `assignments.yaml` was already in the spec's base (`git ls-tree b0cc5164 factory/data/`), so the trail's two-file claim was false when written. The page count goes stale with every R1 landing. FACTORY's own rule "Числа без места не пишутся" also forbids a count without its source. Replacements keep every E key:
r1 NEW: "Status: the plan is approved and the factory is being built. Its craft pages in [factory/craft](factory/craft) and data files in [factory/data](factory/data) grow card by card; there is no factory/tools folder yet."
f1 NEW: "**Состояние.** Фабрика строится: страницы ремесла (страница ремесла — инструкция агенту: как делать работу и по чему её проверят, BOOT, положение 2) появляются в `factory/craft/`, их указатель и другие данные — в `factory/data/`. Инструментов фабрики ещё нет (папки `factory/tools/` нет). Построен каркас форджа — правила и инструменты, которыми фабрику строят. Состояние каждой карточки — в `forge/worklist.yaml`. Всё ниже, кроме страниц и данных, — то, что говорит спека."
DoD bullet 3 keeps only `ls factory/tools`, and c4 drops. Readers: the node that creates factory/tools owns both "no factory/tools" sentences.

F-3 (fix before landing; q2, the RULES E key). "a request no flow fits is a free request" brings back the negative definition that f4 deletes from FACTORY (its gone key "и ни один маршрут к просьбе не подходит"). It contradicts f4 ("only if the goal and scope match the whole flow") and audit scenario 03. Input: "run regression on this change" in chat. The story flow fits it in part, so a RULES reader treats it as not a free request and walks the route. q2 NEW (ASCII): "A missing route row or launch profile leaves the agent-led path of the chosen flow (the same stages and checks, led by the agent), never a free request; a request in chat stays a free request unless its goal and scope match a whole flow."
Sibling in another zone: forge/specs/20261212-free-path-blocks-spec.md b5 NEW "a request no route fits -> a free request" narrows the same way. That spec's reader line saying RULES "A missing route..." stays "unchanged, still true" goes stale with q2. Executor: the free-path spec's r2 (the Lead ruled its F6).

F-4 (fix before landing; b3; BOOT provision 2, one home). b3 copies q1's details into BOOT, so the rule has two homes. b3 NEW: "Every node answers: what if the project does it otherwise, is the factory here not worse than the free agent, and what does it give an agent outside a flow" (+43 B, not +148). BOOT E key: "is the factory here not worse than the free agent, and what does it give an agent outside a flow".

F-5 (non-blocking; section 1, last three lines). The spec answers under a third label, "outside a flow (...)". Its own F5 (a) says "no new label", and specs that copy this one will copy the label. Replace the `free agent:` line and the next one with: "free agent: no -- texts only; outside a flow it gives an agent nothing at run time: it is the rule that makes every later mechanism say what it gives the free agent's own path and keep route demands on the route."

F-6 (input to the F1 question; section 3 bullet 4, F1). The definition is 1014 B, measured by the spec's own command. Under (b) BOOT becomes 5829 (no other pair), 5881 (b2 + short b3) or 5986 (as drafted), against 5120. rules_coordinator becomes 61934-62091 against 60928: 1006-1163 B over, not the spec's "490-650". F1 also omits the cost of (a). session_start prints BOOT whole and never FACTORY, and BOOT says "every forge 2 session knows from its first turn what we build". Under (a), no session sees the definition or the free-request/fallback split at start, and plan item 10 holds for BOOT only through a link. F1 (a)'s bracket, replacement: "[recommended: one home per rule; cost: no session sees the definition at start (session_start prints BOOT, not FACTORY); still 136 B over rules_coordinator (F-1)]". Asking the owner is right; the decision is the Lead's and the owner's.

F-7 (non-blocking; visual/README.md). "Фабрика — набор кубиков для агента: страницы ремесла и знание о проекте" is a second "what the factory is" sentence, and it has no safety clause. Proposed: N1 also owns visual/README.md and adds after that paragraph "Определение фабрики — в [forge/FACTORY.md, раздел 1](../forge/FACTORY.md)." Otherwise the spec says why the caption stays.

F-8 (non-blocking; c5 keeps the agent-led paragraph byte-identical). Its head "запрос подходит к маршруту (например, к истории)" uses the loose "fits" test that the new section 2 replaces with goal and scope. Head NEW: "**Агентский путь** — флоу выбран (скиллом или из чата, см. выше), но". The rest stays as it is, and the pointer spec's quoted phrase is untouched. Executor: N1 (as f5) or the free-path N4.

## Seam and class notes

- F2 (a) holds. No OLD in the free-path spec quotes section 2; only its N4 and reader lines name it (Grep).
- words: no W/D id on BOOT, and the control shows the check firing. rule_cuts is green, so no `rule-reworded` is owed. refs is green, and the plain-text "factory/tools" is not flagged.

## Spot-checks

- Every OLD and anchor counts 1 at HEAD. Controls `## The nine provisions` and `## 1. Что это такое` count 1; one-letter mutants count 0.
- f2 lines 1-3 equal the audit's quoted lines: `True`. BOOT after the pairs is 5064 B, as the spec estimated.
- No code check stops Cyrillic in BOOT: grep `cyrillic` over forge/tools and forge/hooks finds only universality.py and carry.py, both scoped elsewhere (positive control: universality.py found). Under (b) only the spec's E key stops it.
- The "goal and scope" rule comes from audit section 2, which f4 cites.

## Trail

Read: the spec; rulings; plan rows 10-11 and owner question 1; audit sections 1-2 heads; W-521PKP..W-524PKP; README; BOOT; FACTORY 1-70; RULES flow and free-agent lines; visual/README.md; budgets.json; witness.py; free-path spec N4, b5 and readers; frame C2 rows.

Scratch: /tmp/claude-0/s/677096537136/scratchpad/t-10174PKP-1 (`cp -a` of the repo at f1db163c). Script: /tmp/claude-0/s/677096537136/scratchpad/t-10174PKP-2/apply.py, which reads the pairs from the spec text.
- `apply.py <spec> <repo> count` -> 16 rows `1 ...`, `control+ 1 control- 0` twice, `f2 lines1-3 == audit bytes: True`
- `apply.py ... apply` -> `block README.md 7 9 3 lines`, `block README.md 44 50 7 lines`, `block forge/FACTORY.md 31 39 9 lines`, `applied 13`; diff --stat shows the four files (plus a journal that was already dirty)
- witness -> `PASS`, exit 0
- size_ratchet -> `rules_worker: 45325 bytes (ceiling 45568)` / `rules_coordinator: 61169 bytes (ceiling 60928)` / `new: forge/budgets.json::rules_coordinator value 61169 > ceiling 60928` / `boot_page: 5064 bytes (ceiling 5120)`, exit 1. At HEAD: `rules_coordinator: 60920 bytes`, `boot_page: 4815 bytes`
- `ci.py --only words` -> `ok   words`, exit 0. Control: ` (W-524PKP)` added to the b1 line -> `red: forge/BOOT.md:5: owner word on BOOT: cite the plan item that states the rule`, `FAIL words (exit 1)`; restored by byte copy, sha256 `91ec94d093a8ec2c` before and after
- `refs.py check` -> `refs: green`; `rule_cuts.py --base HEAD` -> `cuts: 0 fragments, 0 ids gone, 0 covered`
- definition bytes -> `1014`; `ls factory/craft/*.md | wc -l` -> `17`; `ls factory/data` and `git ls-tree --name-only b0cc5164 factory/data/` -> `assignments.yaml craft-pages.yaml secret-patterns.yaml`; `ls factory/tools` -> `No such file or directory`
