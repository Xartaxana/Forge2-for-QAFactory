# N10a, second file: the texts of the worker rules and roles (L-705ZSB, t-11309ZSB)

Read with `forge/specs/20261228-forge-standalone-n10a-roles-spec.md`. The builder types nothing: the script of section 1 applies every pair, moves every line and writes the new page out of section 2. It writes only after every check has passed.

## 1. The script

N9's script with its own lists. What differs besides the lists: one page in place of two, the ceiling of `rules_worker`, one ledger title, two stops for nodes that have not landed; N9's `STAY` lines and its check of Dispatch form have no use here and are gone.

Copy the block into a scratch file `apply_n10a.py`, then: `python -B apply_n10a.py <worktree root> <path of this file>`.

```python
import os
import sys

ROOT, TEXTS = sys.argv[1], sys.argv[2]
K, O = "CLAUDE.md", "forge/rule-origins.md"
B, R, G = (".claude/agents/builder.md", ".claude/agents/critic.md", ".claude/agents/designer.md")
D, F, M = "forge/product-docs.json", "forge/project/refs.json", "forge/mechanisms.json"
OWN, ROLES = "forge/project/COORDINATOR.md", "forge/project/ROLES.md"
AGENTS, LEDGERS, CEILING = ".claude/agents", "forge/specs/recon/carry", 50000

# (file, first words of the line, page that takes it, changes inside the moved line)
MOVES = [
    (B, "- Add one hand-back line per carry row:", ROLES, []),
    (B, "- A builder changing `factory/` reads", ROLES, []),
    (B, "- A choice you add or meet in `factory/`", ROLES, []),
    (B, "- A builder changing `factory/` writes", ROLES, []),
    (B, "- A builder changing Go code runs", ROLES, []),
    (R, "- One road, on a plan gate", ROLES, []),
    (R, "- A factory node, on a plan gate", ROLES, []),
    (R, "- A residual of the one-road class", ROLES, []),
    (R, "- A new branch, parser or runner check", ROLES, []),
    (R, "- Every choice in a plan or a diff of the factory", ROLES, []),
    (R, "- An exclusion that STAYS", ROLES, []),
    (R, "- A diff that DOORS a site", ROLES, []),
    (R, "- Architecture, as above:", ROLES, [("- Architecture, as above:", "- Architecture (Q10):")]),
    (R, "- A diff with Go code:", ROLES, []),
    (G, "- A spec touching `factory/`", ROLES, []),
    (G, "- A draft of a factory node answers", ROLES, []),
    (G, "- A draft of a factory node carries", ROLES, []),
    (G, "- A spec that lets a language", ROLES, []),
    (G, "- A real difference has three legal forms", ROLES, []),
    (G, "- Anything else (", ROLES, []),
    (G, "- A slice is no exclusion", ROLES, []),
]

PAIRS = [
    # ---- CLAUDE.md
    (K, "# CLAUDE.md -- forge 2 worker rules", "# CLAUDE.md -- forge worker rules"),
    (K, "`.claude/agents/<role>.md`; the return",
        "`.claude/agents/<role>.md`; in `forge/project/ROLES.md`, when it exists, read its Worker duties and, if no dispatch printed it, your role's section; the return"),
    (K, "the old-forge rules it carries (`carry:`, `rows:`; fr: = recon forge-rules, fp: = recon forge-process) and its pointer-only cases stand in `forge/rule-origins.md` under",
        "the ids of the old rules it carries (`carry:`, `rows:`) and its pointer-only cases stand in forge/rule-origins.md, where it exists, under"),
    (K, " In cases, dev1.jsonl = C:/QAFactory/forge-repo/logs/journal/dev1.jsonl; FH-<n> = rows of forge/specs/recon/carry/forge-hooks.*.md.", ""),
    (K, "(case: owner 24.11.2026, D-0035 (fr:A30); FH-2072, FH-2080; dev1.jsonl:3655, a builder report with no witness, fr:A1, fp:A7)",
        "(case: a builder report with no witness)"),
    (K, "(case: W-95 (fp:A28); stale wait loops of old workers piled up, plan record 26.11.2026 01:58)",
        "(case: W-95; stale wait loops of old workers piled up)"),
    (K, "- `factory/` and every release text are English with no Cyrillic (C1-2 checks `factory/`);",
        "- Every release text is English with no Cyrillic;"),
    (K, "PR text: before a push run `python -B forge/tools/universality.py text` on both (PR text as a file);",
        "PR text: read both for it before a push;"),
    (K, "forge documents may be Russian;", "forge documents may be in the project's chat language;"),
    (K, "(case: dev1.jsonl:3257, Cyrillic found in a package by critic t-1217)", "(case: Cyrillic found in a package)"),
    (K, "(tool: B5 `budget.py`)", "(tool: `budget.py`)"),
    (K, "resolved in `forge/PRINCIPLES.md`)", "resolved in `forge/PRINCIPLES.md` or forge/project/PRINCIPLES.md)"),
    (K, "(tool: B13 `refs.py`) (case: RELATED_WORK section 8 item 4, 113 line references measured in the spec)", "(tool: `refs.py`) (case: 113 line references in one spec)"),
    (K, "(case: FH-1007, FH-4151, the old forge", "(case: the old forge"),
    (K, "- For test-factory work, read the factory design linked in forge/BOOT.md before applying a factory card,",
        "- For work on the product, read the design linked in forge/BOOT.md (`product_design` in `forge/project/project.json`, if set) before applying a product card,"),
    (K, "(tool: B11 `worklist.py`)", "(tool: `worklist.py`)"),
    (K, "(case: S9, dev1.jsonl:5031, a designer", "(case: a designer"),
    (K, "(case: B5; an empty search", "(case: an empty search"),
    (K, "in varying body formats, FH-3083)", "in varying body formats)"),
    (K, "(case: plan 3.11, B3: a factory rule read", "(case: a product rule read"),
    (K, "(case: FR-66; seeded scout/T9 T9-1 of 02.12.2026:", "(case: an exam:"),
    (K, "the `local` key of `forge/ci-jobs.json`,", "the `local` key of a CI job,"),
    (K, "- In chat with the owner write in Russian.", "- In chat with the owner write in the project's chat language (`chat_language`)."),
    (K, "(case: t-2133 and t-2132 critics deleted r1..r3 holding a sibling's", "(case: two critics deleted a sibling's"),

    # ---- .claude/agents/builder.md
    (B, "W-258; measure/runs/forge-roles/builder/20261201-2/result.md, 7 of 12", "W-258; in an exam, 7 of 12"),
    (B, "(case: t-10970XKW, six", "(case: six"),
    (B, "(tool: B13 `refs.py check`)", "(tool: `refs.py check`)"),
    (B, "adds its row to forge/mechanisms.json: id,",
        "adds its row to forge/mechanisms.json or its twin in forge/project/: id,"),
    (B, "(`code` of `forge/product-docs.json`)", "(`code` of the project's `docs_data`)"),
    (B, "(case: dev1.jsonl:4898, a", "(case: a"),
    (B, "is named in your report (old forge docs/RUNBOOK.md 9.8).", "is named in your report."),
    (B, "never into the package;", "never into the product;"),
    (B, "a live project is read-only:", "a live project outside this repository is read-only:"),
    (B, "never runs the waiver itself (FR-4, FR-57).", "never runs the waiver itself."),

    # ---- .claude/agents/critic.md
    (R, "(case: FH-3021, a reviewer", "(case: a reviewer"),
    (R, "the line `Architecture, as above` for Q10)", "the line `The class lookup` for Q4)"),
    (R, "is judged by a tier above. (Q11)\n",
        "is judged by a tier above. (Q11)\n- One road: axis 1 of `forge/siblings.md` and the project's ROLES.md. (Q12)\n"),
    (R, "(case: dev1.jsonl:4669, an", "(case: an"),
    (R, "(case: dev1.jsonl:3791, a", "(case: a"),
    (R, "- Architecture: which invariants of the frame spec's section 1 (", "- Architecture: where the project has a frame spec, which invariants of its section 1 ("),
    (R, "the frame invariants, to the owner's principles (P-n, `forge/PRINCIPLES.md`) and to `factory/RULES.md`.",
        "the frame invariants, if any, to the owner's principles (P-n, both PRINCIPLES.md) and to the project's `product_rules`."),
    (R, "(case: t-896, 65 spec rejects of 11-16.11.2026 --", "(case: 65 spec rejects --"),
    (R, "(case: dev1.jsonl:1848, an", "(case: an"),
    (R, "(`.github/workflows/ci.yml` list", "(.github/workflows/ci.yml list"),
    (R, "`gh workflow run ci.yml --ref <branch>`", "gh workflow run ci.yml --ref <branch>"),
    (R, "`--package <dir under factory/>`", "`--package <dir under the Go module's folder>`"),
    (R, "(case: retro 810d6a4b, 4 of 13", "(case: 4 of 13"),
    (R, "ready texts; retro 0d704ee3, three", "ready texts; three"),
    (R, "sentences wrong; retro 01ef0c08, a critic", "sentences wrong; a critic"),
    (R, "(case: t-11044BVV, 25.12.2026:", "(case:"),
    (R, "(case: retro 01ef0c08, three code", "(case: three code"),

    (R, "an unnamed raise is a blocker. (Q9)",
        "an unnamed raise is a blocker, an unexplained `narrowed:` line of the CI row `size` a finding. (Q9)"),
    (R, "a same-shape grep over the package,", "a same-shape grep over the product,"),
    (R, "- Hygiene on a package diff:", "- Hygiene on a product diff:"),

    # ---- .claude/agents/designer.md
    (G, "- Section 1 carries the variety walk of the frame spec's section 1,",
        "- Section 1 carries, where the project has a frame spec, the variety walk of that spec's section 1,"),
    (G, "presence (data), safety (P13) or judgment", "presence (data), safety or judgment"),
    (G, "(case: retro 01ef0c08, 255 lines", "(case: 255 lines"),
    (G, "(case: FH-3021, a reviewer", "(case: a reviewer"),
    (G, "## One road\n", "## One road\n- Axis 1 of `forge/siblings.md` and the project's ROLES.md.\n"),

    # ---- the readers of a moved or changed line
    (OWN, "command: builder.md)", "command: ROLES.md)"),
    (M, "walk of the choices (.claude/agents/critic.md) judges", "walk of the choices (forge/project/ROLES.md) judges"),
    (F, "CLAUDE.md names dev1.jsonl as", "forge/rule-origins.md names dev1.jsonl as"),
    (D, '"forge/project/PAGES.md", ', '"forge/project/PAGES.md", "forge/project/ROLES.md", '),

    # ---- forge/rule-origins.md: the head takes the legend of CLAUDE.md
    (O, "the same commit; no code checks that.\n", """the same commit; no code checks that. A line that moved to a page of
`forge/project/` keeps its ids and notes here under the heading it left.
In the notes, dev1.jsonl = C:/QAFactory/forge-repo/logs/journal/dev1.jsonl; FH-<n> = rows of
forge/specs/recon/carry/forge-hooks.*.md; fr: = recon forge-rules, fp: = recon forge-process.
"""),
    # CLAUDE.md, Worker duties
    (O, '- "Fix the class: a sibling"', """- "One verification run after your" (case: owner 24.11.2026, D-0035 (fr:A30); FH-2072, FH-2080; dev1.jsonl:3655; fr:A1, fp:A7)
- "A wait has a cap" (case: fp:A28; plan record 26.11.2026 01:58)
- "Every release text is English" (case: dev1.jsonl:3257, critic t-1217)
- "Fix the class: a sibling\""""),
    (O, '- "For test-factory work, read the" (case: plan 8)', """- "Refer to a document by" (case: RELATED_WORK section 8 item 4; B13)
- "Session start prints now, last" (case: FH-1007, FH-4151)
- "For work on the product, read" (case: plan 8)"""),
    (O, '`snag" (case: plan record 25.11.2026 22:20)\n', """`snag" (case: plan record 25.11.2026 22:20; B11)
- "A task that does not" (case: S9, dev1.jsonl:5031)
"""),
    (O, '- "A claim about a registry"', """- "A negative claim from a" (case: B5, FH-3083)
- "Before applying a cited rule" (case: plan 3.11, B3)
- "A claim needs a measurement" (case: FR-66; seeded scout/T9 T9-1 of 02.12.2026)
- "A claim about a registry\""""),
    (O, "t-9823JGZ, t-9834JGZ)\n", 't-9823JGZ, t-9834JGZ)\n- "A scratch folder in the" (case: t-2133 and t-2132)\n'),
    # builder.md
    (O, '- "Tests are few and strong" (case: W-85, W-86, W-87, W-100, fr:A20, fp:A9; P20)',
        """- "FIRST, before any edit: the" (case: measure/runs/forge-roles/builder/20261201-2/result.md)
- "Tests are few and strong" (case: W-85, W-86, W-87, W-100, fr:A20, fp:A9; P20; t-10970XKW)"""),
    (O, '- "The first lines of every" (case: RELATED_WORK section 8 item 4)',
        '- "The first lines of every" (case: RELATED_WORK section 8 item 4; B13)'),
    (O, "(case: B16, digest K2, old rule 10)\n", '(case: B16, digest K2, old rule 10)\n- "A file that activates itself" (case: dev1.jsonl:4898)\n'),
    (O, '- "A builder changing `factory/` writes"', """- "A wait loop with no" (case: old forge docs/RUNBOOK.md 9.8)
- "A new refusal names how" (case: FR-4, FR-57)
- "A builder changing `factory/` writes\""""),
    # critic.md
    (O, '- "The verdict is a file"', '- "A critic writes only its" (case: FH-3021)\n- "The verdict is a file"'),
    (O, "`similar:` and\" (case: P12, B6)\n", """`similar:` and" (case: P12, B6)
- "Fit to the spec: every" (case: dev1.jsonl:4669)
- "The builder's decisions on points" (case: dev1.jsonl:3791)
"""),
    (O, '- "Architecture: which invariants of the" (case: D-0055)\n', """- "Architecture: where the project has" (case: D-0055)
- "Plan gate: edges in both" (case: t-896, 11-16.11.2026)
- "The submitter's load-bearing claims are" (case: dev1.jsonl:1848)
"""),
    (O, "FO-168, FO-136\n", """FO-168, FO-136
- "A replacement text you hand" (case: retros 810d6a4b, 0d704ee3 and 01ef0c08)
- "On a plan gate a" (case: t-11044BVV, 25.12.2026)
- "On a plan gate, and in" (case: retro 01ef0c08)
"""),
    # designer.md
    (O, "(case: t-10355MQX)\n", '(case: t-10355MQX)\n- "The spec names, for every" (case: P13)\n'),
    (O, "FO-2062, FO-2063\n", 'FO-2062, FO-2063\n- "An estimate of a node\'s" (case: retro 01ef0c08)\n'),
    (O, "FO-2064, FR-247\n", 'FO-2064, FR-247\n- "The designer writes nothing but" (case: FH-3021)\n'),
]

# one title inside the carry ledgers: 5 places
TITLES = [("CLAUDE.md -- forge 2 worker rules", "CLAUDE.md -- forge worker rules", 5)]

docs, ends = {}, {}


def stop(why):
    sys.exit("stop, nothing written: " + why)


def get(rel):
    if rel not in docs:
        with open(os.path.join(ROOT, rel), encoding="utf-8", newline="") as handle:
            raw = handle.read()
        ends[rel] = "\r\n" if "\r\n" in raw else "\n"
        docs[rel] = raw.replace("\r\n", "\n")
    return docs[rel]


def swap(text, old, new, where):
    if text.count(old) != 1:
        stop("%s: %d times, one expected: %r" % (where, text.count(old), old))
    return text.replace(old, new)


def line_of(rel, start):
    found = [line for line in get(rel).split("\n") if line.startswith(start)]
    if len(found) != 1:
        stop("%s: %d lines start with %r, one expected" % (rel, len(found), start))
    return found[0]


fence = "~" * 3
with open(TEXTS, encoding="utf-8") as handle:
    parts = handle.read().split("\n" + fence + "page ")[1:]
new_pages = {part.split("\n", 1)[0]: part.split("\n", 1)[1].split("\n" + fence)[0] + "\n" for part in parts}
if sorted(new_pages) != [ROLES]:
    stop("page blocks: %s" % sorted(new_pages))
if os.path.lexists(os.path.join(ROOT, ROLES)):
    stop("%s exists already" % ROLES)

for rel, node in ((F, "N8"), (OWN, "N9")):
    if not os.path.isfile(os.path.join(ROOT, rel)):
        stop("%s is absent: %s has not landed" % (rel, node))
with open(os.path.join(ROOT, "forge/tools/dispatch.py"), encoding="utf-8") as handle:
    if ROLES not in handle.read():
        stop("dispatch.py does not print %s: N5 has not landed" % ROLES)

for rel, start, page, edits in MOVES:
    line = moved = line_of(rel, start)
    for old, new in edits:
        moved = swap(moved, old, new, rel + ", moved line")
    if moved not in new_pages[page].split("\n"):
        stop("%s: the block of %s holds another text than this line:\n%s" % (rel, page, moved))
    docs[rel] = swap(get(rel), line + "\n", "", rel)
for rel, old, new in PAIRS:
    docs[rel] = swap(get(rel), old, new, rel)

names = [LEDGERS + "/" + name for name in sorted(os.listdir(os.path.join(ROOT, LEDGERS))) if name.endswith(".md")]
for old, new, due in TITLES:
    seen = sum(get(rel).count(old) for rel in names)
    if seen != due:
        stop("ledgers: %d places, %d expected: %s" % (seen, due, old))
    for rel in names:
        docs[rel] = get(rel).replace(old, new)

general = [K] + [AGENTS + "/" + name for name in sorted(os.listdir(os.path.join(ROOT, AGENTS))) if name.endswith(".md")]
sizes = [sum(len(get(rel).encode("utf-8")) for rel in general), len(new_pages[ROLES].encode("utf-8"))]
print("bytes: general files %d + project page %d = %d of %d" % (sizes[0], sizes[1], sum(sizes), CEILING))
if sum(sizes) > CEILING:
    stop("over the ceiling of rules_worker")

docs.update(new_pages)
for rel, text in docs.items():
    with open(os.path.join(ROOT, rel), "w", encoding="utf-8", newline="") as handle:
        handle.write(text.replace("\n", ends.get(rel, "\n")))
print("written: %d pairs, %d lines moved, %d files" % (len(PAIRS), len(MOVES), len(docs)))
```

As in N9: `docs` holds every file the script read, so an untouched one is written back byte for byte, and `git status --short` shows only the changed ones. A file with mixed line ends would be levelled: `git diff --stat` shows it, and the builder stops.

## 2. The new page, whole

The headings are the role names `dispatch.py` looks for, in lower case, and `Worker duties` for a line that binds every role. `scout` has no line and no heading. Three lines are not moved ones: the two under Worker duties (the project's half of a split line) and the last under critic (owed by the frame's notes).

~~~page forge/project/ROLES.md
# The project's own rules for each role

Worker duties binds every role.

## Worker duties
- `factory/` is English with no Cyrillic (C1-2 checks it).
- Before a push run `python -B forge/tools/universality.py text` on a commit message and, as a file, on PR text.

## builder
- Add one hand-back line per carry row: `carry: <row id> -> <where it lives now> | not done -- <why>`. (tool: B15 `carry.py rows --card X --handback <file>`)
- A builder changing `factory/` reads `factory/RULES.md` whole before the edit and again before the report.
- A choice you add or meet in `factory/` that the dispatch's `otherwise:` line does not name (a list of words, a fork, a state, an answer, a fault) is answered in the report in the same form, `<choice> -> <what happens in a case it does not name>` (factory/RULES.md, Every choice has an otherwise).
- A builder changing `factory/` writes in its report the card's nonblank code lines added and removed, counted by `git diff -U0 <the branch it was cut from>...HEAD -- 'factory/tools/*.go' 'factory/cmd/*.go' ':!*_test.go' | grep -vE '^([+]{3}|---) ' | grep -cE '^[+].*[^[:space:]]'` (`'^-.*[^[:space:]]'` for the removed; only added lines meet the estimate: W-571PGG), and the card's estimate as the dispatch gives it (`estimate: <n>` or `estimate: none`).
- A builder changing Go code runs `python -B forge/tools/go_checks.py staticcheck` once before hand-back, though its job is `local: false` (pre-push skips it), and reports its tail, or why it could not run.

## critic
- One road, on a plan gate and a diff gate alike, with its own verdict line: no language, project or case reaches a shared mechanism outside its three exits -- a data row with a default read by a capability key, one role step taken alike on every side, or the owner's word quoted with its carrier; a non-goal, table row, `unchanged` or `not supported for X` that leaves one outside blocks; a branch serving only the task's own condition with the shared mechanism still reached, or any ordinary condition of the task, is no exclusion; the line is about how the factory's code and texts are written (e.g. project knowledge reaches every role one way, not a way per role), never a reason to fix one form on a project. (Q12)
- A factory node, on a plan gate and a diff gate alike, with its own verdict line: it carries its `project differs:` and `free agent:` answers as factory/RULES.md (Universality across projects) asks, and its harness answer: it works on a harness no package file names (W-662LOQ); a missing answer, `not said`, a fixed form with no road for the person's word, work the factory would do worse than a free agent, or a node that works only on shipped profiles blocks.
- A residual of the one-road class, yours or an earlier verdict's, leaves the verdict as a fix of this round or a proposed node with an id and its owner, never as a line for somebody to pass on: a line for the coordinator to tell someone is a finding itself; the proper tier's coordinator opens the node.
- A new branch, parser or runner check on a language, runner or project name: name its data row or its door; read the scanner's output (`forge/tools/universality.py`) and walk the forms its docstring says it misses.
- Every choice in a plan or a diff of the factory -- a list of words, a fork of the workflow, a state of the environment or of a tool, an answer of the person, a fault: give each one a case it does not name and follow it to the end of the request; a case refused, dropped or bent into a known one, work lost, or a request ended with no door for it, blocks (factory/RULES.md, Every choice has an otherwise); a choice the node did not name is a finding, and `none` is read as a claim to refute. Its own verdict line, `otherwise:`, names the case tried at each choice.
- An exclusion that STAYS (the owner's word, an allow row of `forge/universality-names.json`, or a `default_of` marker the universality scan prints as `default:`, its named door checked to exist) is named in the verdict like a ratchet raise, row by row (what, which mechanism, carrier or node); an unnamed one is a finding.
- A diff that DOORS a site (`remains: <reason>`) gets its reason read.
- Architecture (Q10): the commit or report names the AR-n invariants the diff touches (the critic checks the naming); the change check includes the twins (paired producer/reader); an AR-n touched but unnamed, and a producer removed while a reader stays, are findings, blocking when a reader is starved; VARIETY has its own verdict line: a diff that blocks, defaults silently or hands the role's work to a person on an unknown value blocks when it stops a stage; a package spec whose section 1 lacks the variety walk is a finding, except one whose primary draft started before the variety map landed (no walk owed, the critic answers itself).
- A diff with Go code: the layer also holds the tail of `python -B forge/tools/go_checks.py staticcheck`, or why it could not run: pre-push skips it. (case: pull request 235, ST1005 red on CI after the accept)
- CI row `ties`: read its `boundary:` lines.

## designer
- A spec touching `factory/` names in section 1 the invariants it touches (the frame spec's section 1, the lines of `factory/RULES.md`), with the change check each demands written into the DoD.
- A draft of a factory node answers `project differs:` and `free agent:` as factory/RULES.md (Universality across projects) asks, and whether the node works on a harness no package file names (W-662LOQ); a node that works only on shipped profiles, or an answer the designer cannot give, goes back as a fork, never as `not said`.
- A draft of a factory node carries an `otherwise:` table: every choice it holds or reads (a list of words, a fork of the workflow, a state of the environment or of a tool, an answer of the person, a fault), the agents' own words included, with what happens in a case it does not name; by factory/RULES.md (Every choice has an otherwise) such a case is kept, shown and carried on, and a choice the draft wants closed is a fork.
- A spec that lets a language, a project or a case reach a shared mechanism by another road, or not reach it at all, is a spec defect, whatever the reason. An ordinary condition of the task is no exception, however it is branched on; the designer holds it too. One road is about how the factory's code and texts are written (e.g. project knowledge reaches every role one way, not a way per role), never a reason to fix one form on a project (P31; W-317, W-321).
- A real difference has three legal forms: a data row with a default, read by a capability key, never by the language's name (AR-1); one step the role judges on every side alike (AR-2); or the owner's word, quoted with its carrier beside the line.
- Anything else ("Non-goals: Python path", "not supported for X" as a fact, an "unchanged" row for one language) goes on the forks list with the one-road option recommended and what covering the left-out side costs; the Lead takes it to the owner.
- A slice is no exclusion when the rest is a named node of the same spec; a residual of this class is a node with owns and a test, and a line "tell the owner" closes nothing.
~~~

## 3. The lines the commit owes

Into the commit message as they stand, one per line, no line of the builder's own. Each sentence loses a number or most of its words with its pointer or its named language.

~~~
rule-reworded: "fr: = recon forge-rules, fp: = recon forge-process" -- "its pointer-only cases stand in forge/rule-origins.md, where it exists"
rule-reworded: "In cases, dev1.jsonl = C:/QAFactory/forge-repo/logs/journal/dev1.jsonl" -- "the ids of the old rules it carries"
rule-reworded: "FH-<n> = rows of forge/specs/recon/carry/forge-hooks" -- "the ids of the old rules it carries"
rule-reworded: "factory/ and every release text are English" -- "factory/ is English with no Cyrillic"
rule-reworded: "forge documents may be Russian" -- "forge documents may be in the project's chat language"
rule-reworded: "In chat with the owner write in Russian" -- "In chat with the owner write in the project's chat language"
rule-reworded: "is named in your report (old forge docs/RUNBOOK.md 9.8)" -- "you leave running is named in your report"
rule-reworded: "a role never runs the waiver itself (FR-4, FR-57)" -- "the orchestrator records the word, a role never runs the waiver itself"
rule-reworded: "the line Architecture, as above for Q10" -- "the line The class lookup for Q4"
rule-reworded: "presence (data), safety (P13)" -- "presence (data), safety or judgment"
~~~

Ten; the line on `factory/` may print as `unused:`, which is not red. Section 4 of the spec says why no other cut appears.
