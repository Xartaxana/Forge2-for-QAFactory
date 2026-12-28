# N12: general principles and the project's own (L-705ZSB, t-11289ZSB)

designer: this file (first draft, for the Lead's acceptance)
second file: `forge/specs/20261228-forge-standalone-n12-principles-pages.md` ("pages file"): both pages whole, script P
Память: принципы; общие принципы; принципы проекта / principles; PRINCIPLES.md; principle key -- найдено: W-885ZSB и W-886ZSB (слова владельца), разговор a3462969 от 11-12.11.2026 «все принципы относятся ко всему проекту»; о двух файлах принципов ничего
manifest-skip: a run of any command -- the designer has no shell; expected outputs marked `[unrun]` were read out of the code

## 1. Scope

`forge/PRINCIPLES.md` keeps nine lines in the approved words. `forge/project/PRINCIPLES.md` takes twenty-three lines unchanged, and P33 and P34. `words.py check` reads both files and walks the pages of `forge/project/`. Lands after N6, at any time.

variety: none -- the factory's package does not change; "what if the project is built another way" is answered by its own page of principles.
Frame invariants: I1 (outside the home nothing is judged that a project may do), I2 (the output differs only as section 3 says), I4 (one reader of keys, one walk), I5 (section 2). `factory/RULES.md`: no rule changes; one pointer sentence does.
`project differs:` it writes its own page, or none. `free agent:` nothing here starts or limits an agent, on any harness.

| Check altered | Owner served | Class |
| --- | --- | --- |
| `words.py check`: a key stands once over both files | data (code) | xref |
| the same: a cited key stands in one of them; pages of `forge/project/` too | data (code) | xref |
| the same, at home: a general file cites a principle that does not ship (fork F2) | data (code); which ship is the owner's, W-886ZSB | xref |

Direction of error: the wider walk errs red, and the red line names its door. The adversarial inputs are rows T1 to T4.

## 2. No clause lost, none said twice

The pages hold the texts. P1, P9, P10, P11, P14 and P15 change only in the words the table approved; P12 does not change; the example of P9 stands in the head of the project's page. The two split lines, clause by clause:

| Old clause | New home |
| --- | --- |
| P22: cannot cope, stops, one question | P22 |
| a principle of the whole factory, not the answer to one gate | P34; P22 has its general form, "a rule of all the work, not the answer to one case", as approved |
| when code meets a state it has no move for | P34 (**F1**) |
| says in plain words what failed and what was tried; offers everything that lets work continue | P22 |
| price and consequences of each option for the person | P22 |
| ... and for the story | P34 (**F1**); P22 says "for the work", as approved |
| the chosen one executed with existing commands, a finding recorded | P34 |
| only closed questions, reads only those; a free answer read by the performer of the stage | P34 |
| the run must not suffer; what does not depend goes on | P22 |
| not allowed: standing still with no question, promising and not doing | P22 |
| investigate first; evidence, never the ready text; reads what the code left; asks only what the person can know | P22 |
| one for the whole factory, not a line in each phase | P34 |
| tail, W-421HOU | P22; P34 names the same word as its origin, since its words come from it |
| P27: code owns data, the role judgement and outcome, the person intent | P27 |
| code reads the ticket, diff, attachments and stand, assembles YAML | P33; P27 has "gathers and checks data" |
| carries the person's words, checks keys and cross-references | P33 (**F1**) |
| does NOT decide: obligation closed, case fit, a red is a bug | P33; P27 has "whether a result is fit" |
| the role decides that; a tier above accepts on meaning with a witness | P27 |
| the person decides at gates what only the person knows | P33; P27 has "what the person is responsible for" |
| a role's rule is a tester's experience, not a form procedure | P33 |
| a loss in a handover: data by code, judgement by a charter, acceptance, a question upward | P33 |
| the radius of a change | P33 |

Where two homes are named, the general half is the approved text and the factory half is the old wording; no clause stands in the same words twice.

**The heads.** Each sentence of the old head:

| Old | New |
| --- | --- |
| the form of a line; English rendering of the old forge's page at its sha; what was kept and dropped | the project's page, in the same words |
| a reworded line names the owner's words at its end; numbers are never reused; read the whole line; the Russian decides | the general page, "her" as "the owner's" |
| a cited `P<n>` resolves to exactly one line | the general page, over the two files; its pointer "plan record S7" goes to `rule-origins.md` (class R11) |
| `carry:` lines, two | `rule-origins.md`, whole (class R9) |

The general page says "from 101", never the key with its letter: the page is walked too, and that key would be red in it.

## 3. Code: `forge/tools/words.py` (as N6 leaves it)

```python
PRINCIPLES = "forge/PRINCIPLES.md"
OWN_PRINCIPLES = "forge/project/PRINCIPLES.md"
P_BOOKS = (PRINCIPLES, OWN_PRINCIPLES)
P_FILES = ("CLAUDE.md", "forge/COORDINATOR.md", "forge/rule-origins.md", BOOT, PRINCIPLES)  # a missing file is skipped
P_DIRS = (".claude/agents", "forge/project")  # and every .md page of these
P_CITE_RE = re.compile(r"\bP\d{1,3}\b(?!-\d)")  # t-2054: "fix P11-1" is a fix id, not a principle citation
P_LINE_RE = re.compile(r"- (P\d{1,3}):")
P_DOOR = "(door: cite a key that stands there; a priority is written in words)"


def principle_keys(root):
    """({key: "<file>:<line>"}, red) over both files; a key standing twice is red, both places named. The general file absent:
    None. The project's absent: a project with no principle of its own."""
    if text_lines(root, PRINCIPLES) is None:
        return None, ["%s: absent: no P<n> citation can resolve (door: restore it from git)" % PRINCIPLES]
    first, red = {}, []
    for rel in P_BOOKS:
        for n, line in enumerate(text_lines(root, rel) or [], 1):
            m, here = P_LINE_RE.match(line), "%s:%d" % (rel, n)
            if m and first.setdefault(m.group(1), here) != here:
                red.append("%s: %s stands twice, first at %s (door: keep one; a new principle takes a number not used yet)"
                           % (here, m.group(1), first[m.group(1)]))
    return first, red


def principle_cites(root):
    """(file, line, key) of every P<n> in the walked pages; the key that opens a principle's own line is no citation."""
    pages = list(P_FILES)
    for folder in P_DIRS:
        top = os.path.join(root, folder)
        pages += [folder + "/" + n for n in sorted(os.listdir(top)) if n.endswith(".md")] if os.path.isdir(top) else []
    for rel in pages:
        for n, line in enumerate(text_lines(root, rel) or [], 1):
            own = P_LINE_RE.match(line) if rel in P_BOOKS else None
            for key in P_CITE_RE.findall(line[own.end():] if own else line):
                yield rel, n, key


def principle_findings(root, cfg):
    """(red, listed, count): every P<n> of the walked pages stands in one of the two files; P05 is not P5 (keys are literal)."""
    first, red = principle_keys(root)
    cites = list(principle_cites(root))
    if first is None:
        return red, [], len(cites)
    red += ["%s:%d: %s no such principle in %s or %s %s" % (c + P_BOOKS + (P_DOOR,)) for c in cites if c[2] not in first]
    held = ["%s:%d: %s" % c for c in cites if cfg["forge_home"] and general(c[0], cfg) and first.get(c[2], "").startswith(OWN_PRINCIPLES)]
    note = ["general files cite principles that do not ship (door: say it in the rule's own words): " + ", ".join(held)] if held else []
    return (red + note, [], len(cites)) if STRICT else (red, note, len(cites))
```

In `check`: `r4, l4, pcount = principle_findings(root, cfg)`, and `l4` joins the listed rows. The docstring's lines on `P<n>` name both files and "every page of `.claude/agents/` and `forge/project/`". `add`, `promote`, `show` and `resolve` do not call these functions (Grep: `check` is the one caller), so a fault in a principle page never stops a record.

Output here, before and after both commits: `principle citations` 14, then 31 (23 after commit 1); one new line, `listed: general files cite principles that do not ship ...`, which names two places of `designer.md`, P13 and P31; the count in `general files cite <n> records` falls from 131 to 124; the `scope mismatch` rows of the old page move with their lines: 15 there before, 2 there and 14 on the project's page after (P34 names W-421HOU once more). No red line; `citations` stays 2852.

## 4. Lines owed by the commit of the move

Exactly one, in the message of commit 2:

```
rule-reworded: "must resolve to exactly one line here" -- "must resolve to exactly one line of the two files"
```

Why: that sentence loses the number of its pointer ("S7"), and `rule_cuts.py::best` keeps no fragment that lost a number. `rule-reworded` needs no owner's word. Everything else:
- the twenty-three lines stand in the head set unchanged: `forge/project/*.md` is in `files` since N1, so `removed` does not see them;
- each reworded sentence keeps its key's number and, by my reading, at least 0.7 of its weight against 0.6 needed (`estimate`; command in section 7). The builder expects `paired:` lines for P1, P9, P10, P11, P14, P15, P22, P27 and the head, and `cuts: 1 fragments, 0 ids gone, 1 covered`;
- the carry ids stay visible in `rule-origins.md`.
If another fragment is printed as cut, the builder stops and returns it; he words no line of his own.

**`forge/rule-origins.md`**: in the head, `forge/PRINCIPLES.md` joins the list of files; at the end, two sections:

```
## forge/PRINCIPLES.md::How this file is read

carry: FR-203
- "A `P<n>` cited in" (case: plan record S7)

## forge/PRINCIPLES.md::Principles

carry: FR-209, FR-211, FR-218, FR-219, FR-220, FR-221, FR-222, FR-224, FR-226, FR-227, FR-228, FR-229, FR-231, FR-232, FR-263, FR-264, FR-265
```

`rule_cuts.walk` takes such a heading as the place, so `carry.py` finds every id at the home its ledger row names. That is why the general page keeps the headings `How this file is read` and `Principles` letter for letter.

**One ledger row.** `forge/specs/recon/carry/forge-skills.1.md`, row FS-43, names the old title of the page as its home. Its `where` becomes `forge/PRINCIPLES.md::How this file is read`, where "Numbers are never reused" now stands. Without it `carry.py check` is red.

**Ties.** Two rows leave: `forge/PRINCIPLES.md::factory`, `forge/PRINCIPLES.md::old-forge`. The rows of `words.py` stay: they come from the path of the plan (N14).

**Mechanism row.** None is owed, before N8 or after: rows are asked for code files and `*.json`, no page has one today (Grep of `mechanisms.json`: the one hit is the row of `words.py`, whose words stay true). No row of `budgets.json` counts either page.

## 5. Readers

| Reader | Answer |
| --- | --- |
| `words.py`, `test_words.py` | changed |
| `factory/RULES.md`, head | changed: "`P<n>` is a line of `forge/PRINCIPLES.md` or of `forge/project/PRINCIPLES.md`." Most of the keys it cites moved. Its P22 and P27 are answered by the head of the project's page |
| `forge/FACTORY.md`, the paragraph on the living set | changed: "`PRINCIPLES.md` и `project/PRINCIPLES.md` (принципы владельца: общие и принципы фабрики)". The diagram stays: the name in it is still true |
| `forge/product-docs.json`, `texts.files` | changed: `forge/project/PRINCIPLES.md` after `forge/PRINCIPLES.md`; the lines about the product are there now |
| `visual/README.md` | changed: P32 moved, so text and link become `forge/project/PRINCIPLES.md` and `../forge/project/PRINCIPLES.md` |
| `forge/rule-origins.md`, ledger row FS-43, `baselines/ties.json` | changed, section 4 |
| `CLAUDE.md`, the line on keys | N10: "resolved in `forge/PRINCIPLES.md` or `forge/project/PRINCIPLES.md`". Until then the head of the general page sends the reader on |
| `critic.md`, the plan gate; `idea-goal`, row 3 | N10: "the principles (both files)". The same |
| `designer.md` (P13, P31), `session-retro` (P18) | N10 drops the keys (principles table) |
| `forge/BOOT.md` (P1, P7, P27, P31) | left: all four resolve; its P27 at "the answer is kept verbatim" is P27 with P33 by the page's head |
| `rule-origins.md` (P8, P12, P20, P27, P31); `COORDINATOR.md` (`P11-1`) | left: they resolve; a fix id is no citation |
| `mechanisms.json`, `rule-cuts.json` | left: section 4; both globs stand |
| `carry.py`, `rule_cuts.py`, `refs.py` | left; `refs.py` scans the new page once N8 has landed |
| the other rows of the carry ledgers | left: their home is a heading that stands; the general page names the second one |
| `run_test.go` (matches `PRINCIPLES.md` by its bare name), other Go comments with a key | left: true for either file |
| `test_rule_cuts.py`, `test_worklist.py` (writes an empty general page) | left: invented trees; an empty page and no cite stay green |
| `measure/seeded/forge/**` | left: the exam's export is pinned to an older commit (frame, notes) |
| P1 to P9 as priorities, phases or probe names (work list, tests, models, `measure/`) | left: not walked |

If N10 lands first, the builder greps its three texts for `forge/project/PRINCIPLES.md` and reports a missing one.
Blind spot: a path built from parts. Grep `PRINCIPLES` over `forge/tools`, `forge/hooks`, `forge/board`, `measure/tools`, `forge/mods`, `.codex`, `.github`: `words.py` only (control: the same pattern hits `test_words.py` and `test_rule_cuts.py`).

## 6. Edges

| Edge | Outcome | Shown by |
| --- | --- | --- |
| Nine, twenty-three word for word, P33, P34 | script P: `general True own True 9 25`, `differ: [] P12 equal: True` | pages file |
| Clauses of P22 and P27 | section 2 | the critic reads it against the old lines |
| General page free of the project's name | both ties rows go | `ties.py --home` |
| A key in both files; twice in one | red, both places named | T1; the existing `P7` row |
| P101; P05; `P11-1` | judged; not P5; no citation | T2; the existing `P40-1` row |
| A priority in words of the walked pages | "P1" resolves to the principle and is not seen; a number that is no key is red and the door says how to write it. No detector for the first | T2 (same branch) |
| The walk | `CLAUDE.md`, `COORDINATOR.md`, `rule-origins.md`, `BOOT.md`, the general page, `.claude/agents/*.md`, `forge/project/*.md` | T2, T3; the existing row "3 principle citations" |
| A page of another project | may cite the nine and its own; P2 there is red until the project has one | T2 |
| Project's page absent | no line; a key cited from it is red | the existing row `P32, P0` |
| Project's page empty, or the starter of N7 | green, no key; the starter holds none (read) | T4; row 3 of N7's walk stays |
| A line not of the form (`* P101: t`) | the page is walked, so its own key is red there | T3 |
| General page absent | one red, no red per citation, exit 1 | the existing row |
| A general file cites a principle of the project, at home | green and listed until N14, then red by `STRICT`; the two lines of `designer.md` leave with N10 | T5 |
| The same outside the home | red when the key is in neither file; no such project starts before N10 | T2 |
| `session-retro` and P18 | not seen: skills are not walked; N10 | not applicable: outside the walk by the frame |
| `BOOT.md` keys | all four resolve | `words.py check` |
| `add` and `promote` | read no principle | not applicable: one caller, section 3 |
| Lands before N8 | `refs.py` does not scan the new page yet; its lines hold no card, plan or `L-` key and no line reference (read) | after N8: `refs.py check` green |
| Lands after N8 | nothing differs in the card but the base of `ties.json` | rerun `ties.py --home --update` after merging main |

**Battery `record-file`**, reader `principle_keys` (a page of text, one key per line):

| Row | Answer |
| --- | --- |
| absent file | general: the existing row; the project's: `P32, P0` |
| empty file | T4; `test_worklist.py` for the general one |
| a key absent | a cite to it is red: T2 |
| a key null, a value of the wrong type | not applicable: a line has no typed value; a line with no text is still a key, as today |
| a very large file | not applicable: a tracked page read whole, as every rule file |
| a duplicate key | T1, and the existing row |
| an unknown extra key | T3: a line not of the form |
| a value out of range | four digits are no key and no citation, as three were before |
| a new key read through an existing reader | T2: three digits |
| a row a new release no longer permits | not applicable: every old line stays legal |

No missing row was found for `forge/batteries.json`.

otherwise:

| Choice | A case it does not name |
| --- | --- |
| Which home a clause has (section 2) | fork F1; the clause stands on the project's page meanwhile |
| Key in neither file | red with the door |
| A page that cannot be read | general: "absent"; the project's: no keys, so its cites are red |
| `rule_cuts.py` prints another cut | the builder stops, to the Lead |

## 7. Tests and the builder's card

Added code, `estimate`: 45 nonblank lines (28 leave). Tests, `estimate`: 24. Command: `git diff --stat` of commit 1. Strongest first; T1 to T4 are rows of the table `CHECK`, `OWN` is `words.OWN_PRINCIPLES`, the general page is the table's `P31`. `@n` below stands for a colon and the line number n, as the tool prints them (`refs.py` refuses a real line reference in a spec).

test: T1 `{OWN: "x\n- P7: t\n"}` -> 1, `forge/project/PRINCIPLES.md@2: P7 stands twice, first at forge/PRINCIPLES.md@7`
test: T2 `{OWN: "- P101: t\n", "forge/project/ROLES.md": "P101, P05, P11-1 (P102)"}` -> 1, `ROLES.md@1: P102 no such principle`, `ROLES.md@1: P05 no such principle`, `3 principle citations`
test: T5 `test_a_general_file_citing_a_principle_of_the_project`: `{OWN: "- P101: t\n", "CLAUDE.md": "P101", "forge/project/ROLES.md": "P101"}`: exit 0, the listed line holds `CLAUDE.md@1: P101` and not `ROLES.md@1`; `STRICT` true: exit 1; `forge_home` false: exit 0 and no `do not ship`
test: T3 `{OWN: "* P101: t\n"}` -> 1, `forge/project/PRINCIPLES.md@1: P101 no such principle`
test: T4 `{OWN: "# own\nfrom 101\n", "forge/project/ROLES.md": "P20"}` -> 0, `1 principle citations`

Existing rows of these functions, eight: BOOT `P1`; BOOT `P99`; `3 principle citations`; `P32, P0`; general page absent; `P40-1`; `P7` twice; `rule-origins.md` `P99`. **None changes its value:** the texts keep their beginnings, and the keys that open the 31 lines of the general page are not counted.
What `test_words.py` opens for these rows: files of its own temporary tree only. No test reads the two real pages: they are rule text (`TESTING.md` item 1), judged by `words.py check` in CI.

**Card (one; it fits one builder)**
- goal: both pages stand, and `words.py check` judges keys over the two.
- given: this file, the pages file, `words.py` and `test_words.py` of the landed N6, `factory/RULES.md` whole (the report carries the pass by its headings; one pointer sentence in its head changes).
- owns: `forge/tools/words.py`, `forge/tests/test_words.py`, `forge/PRINCIPLES.md`, `forge/project/PRINCIPLES.md` (new), `forge/rule-origins.md` (head and two sections), `forge/specs/recon/carry/forge-skills.1.md` (row FS-43), `forge/baselines/ties.json`, `forge/product-docs.json`, `forge/FACTORY.md`, `factory/RULES.md`, `visual/README.md` (one place each).
- commit 1: code and tests. With no second page the check is as before.
- commit 2, whole: both pages, `rule-origins.md`, the ledger row, the four pointers, `python -B forge/tools/ties.py --home --update` (two rows removed, none added); the message carries the line of section 4. Pages and pointers may not be parted: twenty-three keys would be red between them.
- alone: `words.py` has one writer at a time (N6, N12, N14); `rule-origins.md` too (N9, N10, N11).
- DoD, each output in the hand-back:
  - `python -B -m pytest forge/tests/test_words.py -q -p no:cacheprovider`: green
  - script P: the two lines of the pages file
  - `python -B forge/tools/words.py check`: exit 0, no red line, and the differences section 3 names
  - `python -B forge/tools/rule_cuts.py --base B`: exit 0, one fragment covered, no `unused:` line
  - `python -B forge/tools/carry.py check`; `python -B forge/tools/refs.py check --base B`; `python -B forge/tools/ties.py --home --base B`: green
  - `python -B forge/tools/ci.py --only size,lint,suppress,product-docs --base B`: green
- stop: another cut; a red citation; script P prints a difference that a copy from the old page does not cure.
- the diff in `factory/` is one sentence for the builders of the factory: no behaviour, no CHANGELOG line; `RULES.md` is not in the package (`forge/factory-build.json`, `package`).

**For later nodes.** N10: the three texts and the three keys of section 5. N14: `STRICT` also turns the listed line red; W-886ZSB, W-421HOU and W-431HOU, cited by the general page, join the records to promote.

## 8. Forks

- **F1. Three clauses the principles table does not place:** "when code meets a state it has no move for", "the consequences for the story" (P22), "carries the person's words, checks keys and cross-references" (P27). (a) They stay with the factory, in P34 and P33 -- recommended and drafted: the table says what is left stays word for word, and the approved general texts are not touched. (b) They are taken as covered by the general words ("for the work", "checks data") and dropped: shorter, but a clause of the owner's goes without her word. (c) They join the general lines: that rewords what she approved.
- **F2. A general file that cites a principle of the project, at home.** (a) One listed line now, red by `STRICT` after N14, as N6 does for records -- recommended and drafted: about 3 lines of code; otherwise the forge ships a key that is red in every other project and nobody here sees it. (b) Nothing: N10 removes the known three, a later one is found only by the first new project.
- **F3. How the nine bind the factory.** The approved texts say "agent", "the work", "in different places" where the old ones said "role", "stage". (a) One line in the head of the project's page says that in the factory these are also its roles, stages and gates -- recommended and drafted: the owner's re-check asked which principles ship, not that P1 or P11 loosen for the factory's roles. (b) No line: the reader infers it.

Ruled by the Lead, 28.12.2026, the owner away, until the Architect's check: (a) in all three. F1 (a) drops nothing of the owner's; F3 (a) adds one line to the project's page and changes no approved text.

## 9. Small choices closed

- The general page is walked too, and the key that opens a principle's line is not counted, so the counts of the old tests stand.
- Only `forge/project/*.md` of the first level, as `rule-cuts.json` and `refs.json` have it.
- No line for an absent project page: it is a lawful state, and any cite into it is red.
- The ledger rows of principles that moved are not repointed (about twenty): the frame sends `carry:` lines whole to `rule-origins.md`, and the ledger is a closed history.
- P33 and P34 open with "The factory's part of P27 / P22", then the old words.

## 10. Reading trail

- Whole: the principles table, the facts file, `PRINCIPLES.md`, both frame parts, `words.py` of N6, `rule_cuts.py`, `rule-cuts.json`, `carry.py`, `ties.py`, `refs.py`, `rule-origins.md`, `BOOT.md`, `TESTING.md`, `project.json`, `product-docs.json`, `budgets.json`, N8's draft.
- In part: `test_words.py` (1-420, 725-794), `test_worklist.py` (the promote merge), N7's draft (60-329), N6's draft (1-130), `factory/RULES.md` (1-12, 17), records W-859TFE, W-860TFE, W-885ZSB to W-887ZSB, the row of `words.py` in `mechanisms.json`, ledger row FS-43.
- By Grep: ledger homes in `PRINCIPLES.md` (38 rows, three headings); keys of three digits in the walked pages: none (control, two digits: 39 lines); scope of the word records cited by the pages, unchanged from today.
- `estimate, not verified`: every output, the shares of section 4, all line counts; `size_ratchet.py::MECH` was seen only by its first line.

similar: skills cite principles and are not walked (one hit today, `session-retro`); `factory/RULES.md` and `FACTORY.md` cite keys no code judges; N9 and N10 meet the same trap: a renamed or moved heading that a carry ledger names turns `carry.py` red.
friction: `carry.py` and its ledgers were not in `given`, though they fix two headings of the page and one row; reading them whole cost more than the page itself.
