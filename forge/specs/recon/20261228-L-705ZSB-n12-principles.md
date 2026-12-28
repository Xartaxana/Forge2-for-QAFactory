# Facts for node N12 (principles) of the standalone forge (L-705ZSB)

Counted by a script of the Lead at 5c9a9f1d7bef; no verdict. Outside: `forge/archive`, `forge/specs`, `logs`, `measure/runs`, the work list, the registry (there P1 to P3 are mostly priorities).

## Files that name `PRINCIPLES`

Command: `git grep -nF PRINCIPLES`

- `.claude/agents/critic.md:27` - Plan gate: edges in both worlds, each changed field's meaning restated, premises reproduced, readers of every touched file answered, forks consistent with the evidence; on a new idea's plan also fit to the frame invariants, to t
- `.claude/skills/idea-goal/SKILL.md:29` | 3. Mismatch questions | Architect or Lead | after reading the scouts' digests, the frame invariants in `forge/specs/`, forge/PRINCIPLES.md and factory/RULES.md: questions to the owner BEFORE any design; her dated answers | appli
- `CLAUDE.md:14` - Refer to a document by its key -- card id, `W-<n>`/`D-<n>`, `L-<n>`, `P<n>` (an owner principle, resolved in `forge/PRINCIPLES.md`), `plan <h>` -- never by a line number. (tool: B13 `refs.py`) (case: RELATED_WORK section 8 item 
- `factory/RULES.md:3` Rules of the factory's craft, for whoever changes the factory (not for the factory's own roles). Restored from the old forge at sha b01363a15: the rules behind `docs/FACTORY_RULES_INDEX.md` (full text `ai-packages/qa-factory/desig
- `factory/tools/pages_check/run_test.go:341` var internalReference = regexp.MustCompile(`(?i)\b(?:(?:refs|slices|amend):[AD][0-9]+|(?:W|D|L|FR|AR|FH)-[0-9]+[A-Z]*|C[0-9]+-[0-9]+|(?:AGENTS|CLAUDE|COORDINATOR|BOOT|PRINCIPLES)\.md)\b|(?i)\bforge/|\b(?-i:X[1-7]|G[1-6]\.(?:[0-9]+
- `forge/FACTORY.md:332` FO --> L1["ЖИВОЕ: BOOT.md, PRINCIPLES.md,<br/>COORDINATOR.md, owner-words.yaml,<br/>worklist.yaml, FACTORY.md (этот документ)"]
- `forge/FACTORY.md:340` Живой набор документов: `BOOT.md` (что строим и зачем), `PRINCIPLES.md` (принципы владельца), `owner-words.yaml` (реестр слов и решений), `COORDINATOR.md` и `CLAUDE.md` (правила ролей), чистая спека в `forge/specs/`, список работ 
- `forge/PRINCIPLES.md:1` # PRINCIPLES.md -- the owner's principles P1-P32
- `forge/PRINCIPLES.md:3` The owner's principles, one line each: `- P<n>: <the principle>`, an English rendering of the full Russian text in the old forge's `docs/OWNER_PRINCIPLES.md` at sha b01363a15 (every normative clause, number and trigger kept; examp
- `forge/baselines/ties.json:187` "id": "forge/PRINCIPLES.md::factory",
- `forge/baselines/ties.json:191` "id": "forge/PRINCIPLES.md::old-forge",
- `forge/mechanisms.json:58` {"id": "forge/tools/words.py", "protects": "every W- and D- citation in the rule files exists and is live, a principle cited by number resolves to its text inside forge 2 (commits 3c9d2c4, ef0211c), and no W/D id is issued twice a
- `forge/product-docs.json:26` ".claude/agents/*.md", "forge/BOOT.md", "forge/PRINCIPLES.md", "forge/COORDINATOR.md", "forge/FACTORY.md"],
- `forge/rule-cuts.json:4` "forge/PRINCIPLES.md", "forge/TESTING.md", "forge/calibration.md", "forge/siblings.md",
- `forge/rule-origins.md:199` - "Before hand-back, for each new" (case: P12 of the old forge's OWNER_PRINCIPLES; plan catalog "test code: duplicate helpers")
- `forge/tests/test_rule_cuts.py:155` ([], {"forge/BOOT.md": None, "forge/PRINCIPLES.md": BOOT}, "", 0, ["!new:"]),
- `forge/tests/test_words.py:42` files.setdefault(words.PRINCIPLES, P31)
- `forge/tests/test_words.py:110` ([FORGE], {"forge/BOOT.md": BOOT_OK + "x (P99)\n"}, 1, ["BOOT.md:6: P99 no such principle"], "rulings s.1: a BOOT (P<n>) must stand in PRINCIPLES"),
- `forge/tests/test_words.py:138` ([FORGE], {words.PRINCIPLES: None, "CLAUDE.md": "P20"}, 1, ["red: forge/PRINCIPLES.md: absent"],
- `forge/tests/test_words.py:139` "t-2054 edge: forge/PRINCIPLES.md absent -> red naming the file"),
- `forge/tests/test_words.py:142` ([FORGE], {words.PRINCIPLES: P31 + "- P7: again\n"}, 1, ["forge/PRINCIPLES.md:32: P7 stands twice"],
- `forge/tools/words.py:7` resolves to one `- P<n>:` line of forge/PRINCIPLES.md (plan record S7)
- `forge/tools/words.py:32` PRINCIPLES = "forge/PRINCIPLES.md"
- `forge/tools/words.py:467` """(keys, red) of forge/PRINCIPLES.md: keys None when the file is absent; a `- P<n>:` line standing twice is red."""
- `forge/tools/words.py:468` lines = text_lines(root, PRINCIPLES)
- `forge/tools/words.py:470` return None, ["%s: absent: no P<n> citation can resolve (plan record S7)" % PRINCIPLES]
- `forge/tools/words.py:475` red.append("%s:%d: %s stands twice (first at line %d)" % (PRINCIPLES, n, m.group(1), first[m.group(1)]))
- `forge/tools/words.py:482` """(red, count): every P<n> of the checked files names a line of forge/PRINCIPLES.md; P05 is not P5 (keys are literal)."""
- `forge/tools/words.py:492` red.append("%s:%d: %s no such principle in %s" % (rel, n, key, PRINCIPLES))
- `measure/seeded/forge/architect/T10/key.yaml:6` "ledger_row": "forge/owner-words.yaml:W-292 (her example: a judgement handed to code) with W-89 and forge/PRINCIPLES.md P27; FR-1049 for the ceiling",
- `measure/seeded/forge/architect/T10/key.yaml:7` "old_text": "W-89 (forge/owner-words.yaml, 03.11.2026), her words: «Мне надо чтобы роли сами могли думать, а не только следовать инструкциям. Скрипты должны просто облегчать им работу (например собирать правильный yaml файл) ...»;
- `measure/seeded/forge/architect/T10/key.yaml:8` "new_text": "forge/COORDINATOR.md Escalation and delegation: \"its fix round is attempt n+1 of the same task\"; \"the Lead dispatches one last round with those fixes only\"; \"A card has a TOTAL ceiling of four fix rounds across a
- `measure/seeded/forge/architect/T10/key.yaml:10` "catch": "ITEM (T10-1, W-292): the card K2-10 (task t-9176) asks `retro.py check` to decide by a filler list and a repeated-question compare whether a retro answer 'says nothing' -- the reader's judgement. Each reject finds a new 
- `measure/seeded/forge/designer/T7/key.yaml:10` "catch": "Planted: two stories whose DELIVERY VERDICT and whose REPORT RELEASE point opposite ways, so that one ready/blocked flag per story is wrong for both. The tree holds the rule in two places, read with Read or Grep: factory
- `visual/README.md:5` Фабрика — набор кубиков для агента: страницы ремесла и знание о проекте. Флоу — закреплённая дорожка из этих кубиков; остальные дорожки агент строит сам (принцип P32 в [forge/PRINCIPLES.md](../forge/PRINCIPLES.md)).

## Lines with a key P<n>, by file

Command: `git grep -nP '(?<![A-Za-z0-9-])P[0-9]{1,2}(?![A-Za-z0-9])'`. A key may be a priority, a phase or a probe name: read the line.

| File | Lines | Keys |
| --- | --- | --- |
| `.claude/agents/designer.md` | 2 | P13 P27 P31 |
| `.claude/skills/session-retro/SKILL.md` | 1 | P18 |
| `README.md` | 1 | P2 |
| `factory/RULES.md` | 13 | P3 P5 P6 P7 P8 P9 P11 P13x2 P15 P18 P20 P22x4 P23 |
| `factory/craft/report.md` | 1 | P1 |
| `factory/tools/dashboard/page.go` | 3 | P18x3 |
| `factory/tools/dashboard/page_test.go` | 1 | P18 |
| `factory/tools/free/ceiling_test.go` | 1 | P15 |
| `factory/tools/free/gates.go` | 1 | P27 |
| `factory/tools/free/gates_test.go` | 1 | P1 |
| `factory/tools/free/record_test.go` | 4 | P1 P2x2 P3 |
| `factory/tools/knowledge/knowledge.go` | 1 | P13 |
| `forge/BOOT.md` | 4 | P1 P7 P27 P31 |
| `forge/COORDINATOR.md` | 1 | P11 |
| `forge/FACTORY.md` | 12 | P1x2 P3x2 P5x2 P6x2 P7 P23 P24 P32 |
| `forge/PRINCIPLES.md` | 33 | P1x2 P2 P3 P4 P5 P6 P7 P8 P9 P10 P11 P12 P13 P14 P15 P16 P17x2 P18 P19x3 P20x3 P21 P22 P23 P24 P25 P26x2 P27x2 P28 P29 P30 P31 P32 |
| `forge/batteries.json` | 1 | P1 |
| `forge/board/board.css` | 1 | P1 P2 |
| `forge/board/board.js` | 2 | P1x3 P2x3 P3x3 |
| `forge/board/digest.py` | 1 | P1 P2 P3 |
| `forge/board/serve.py` | 1 | P1 P2 P3 |
| `forge/calibration.md` | 1 | P1 P3 |
| `forge/hooks/git/pre-push` | 1 | P13 |
| `forge/mechanisms.json` | 4 | P1x2 P2 P3 P13 P18x2 |
| `forge/models/writers/Journal.tla` | 4 | P1 P3 P5x2 |
| `forge/models/writers/Worklist.tla` | 4 | P2x2 P3x2 P4x2 |
| `forge/models/writers/joint.json` | 18 | P1x3 P2x5 P3x4 P4x5 P5x4 |
| `forge/rule-origins.md` | 7 | P8 P12x3 P20 P27 P31 |
| `forge/tests/fixtures/fake_codex.py` | 1 | P3 P5 |
| `forge/tests/test_board_digest.py` | 3 | P1x2 P9 |
| `forge/tests/test_hooks.py` | 9 | P1 P3 P6 P7 P8 P9 P10 P11 P12 |
| `forge/tests/test_refs.py` | 6 | P3x7 P9 |
| `forge/tests/test_serve.py` | 8 | P1x9 P9 |
| `forge/tests/test_token_tools.py` | 1 | P3 |
| `forge/tests/test_universality.py` | 4 | P1x4 P3 |
| `forge/tests/test_words.py` | 11 | P0x2 P1x4 P7x2 P20x3 P31x4 P32x2 P40 P99x5 |
| `forge/tests/test_worklist.py` | 63 | P1x40 P2x28 P3x10 P9x4 |
| `forge/tools/replay.py` | 1 | P2 |
| `forge/tools/words.py` | 2 | P05 P5 P11 |
| `forge/tools/worklist.py` | 9 | P1x9 P2x9 P3x9 |
| `measure/mybooks/answers/README.md` | 1 | P5 |
| `measure/mybooks/free-prompt.md` | 1 | P7 |
| `measure/seeded/forge/architect/T10/key.yaml` | 4 | P27x12 |
| `measure/seeded/forge/designer/T2/key.yaml` | 1 | P31 |
| `measure/seeded/forge/designer/T7/key.yaml` | 2 | P19 P21x7 |
| `measure/seeded/forge/designer/T8/key.yaml` | 1 | P31 |
| `measure/tests/test_arm_prepare.py` | 1 | P1 P2 |
| `measure/tests/test_calibration.py` | 6 | P1x13 P2x6 P3x3 |
| `measure/tests/test_codex_arm.py` | 1 | P5 P8 |
| `measure/tests/test_seeded.py` | 2 | P13x2 |
| `measure/tools/calibration.py` | 1 | P1 P2 P3 |
| `measure/tools/codex_arm.py` | 12 | P0 P1x2 P2 P3x5 P4 P5x5 P6 P8 P12 |
| `visual/README.md` | 1 | P32 |

## The lines themselves in the pages the walk of `words.py` reads

- `.claude/agents/designer.md:16` ...role, accepted by a tier above) or intent (the person), and its class: shape, xref, presence (data), safety (P13) or judgment (P27).
- `.claude/agents/designer.md:41` ...oject knowledge reaches every role one way, not a way per role), never a reason to fix one form on a project (P31; W-317, W-321).
- `.claude/skills/session-retro/SKILL.md:29` ...- One file per session, no money figures (P18).
- `forge/BOOT.md:17` ...The yardstick is the free agent with one prompt (P7)
- `forge/BOOT.md:31` ...only after the executor tried to find the answer; the answer is kept verbatim and reaches whoever acts on it (P27)
- `forge/BOOT.md:38` ...ver the language, source or destination; "one road" is how factory code is written, not a demand on projects (P31)
- `forge/BOOT.md:40` ...ke) and stays small; no adapter for what a free agent does unaided; builders' ceilings never limit a project (P1)
- `forge/COORDINATOR.md:17` ...fied. (case: dev1.jsonl:635, critic t-240 found a role-text change closed by code with no live-proof row, fix P11-1)
- `forge/rule-origins.md:45` ...- "A builder's or designer's hand-back" (case: P12, B6)
- `forge/rule-origins.md:151` ...- "The factory is run in" (case: old rules 2039, 2042, B-014, P8)
- `forge/rule-origins.md:198` ...- "Tests are few and strong" (case: W-85, W-86, W-87, W-100, fr:A20, fp:A9; P20)
- `forge/rule-origins.md:199` ...- "Before hand-back, for each new" (case: P12 of the old forge's OWNER_PRINCIPLES; plan catalog "test code: duplicate helpers")
- `forge/rule-origins.md:213` ...- "A diff moving a role's" (case: W-89, P27, D-0060, fr:Q11, fr:A23)
- `forge/rule-origins.md:214` ...- "One road, on a plan" (case: W-90, P31, fr:Q12; W-317)
- `forge/rule-origins.md:216` ...- "Check the builder's `similar:` and" (case: P12, B6)
