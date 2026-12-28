# N9, second file: the texts of the coordinator pages (L-705ZSB, t-11295ZSB)

Read with `forge/specs/20261228-forge-standalone-n9-coordinator-spec.md`. The builder types nothing: the script of section 1 applies every pair, moves every line and writes both new pages out of section 2. It writes only after every check has passed.

## 1. The script

Copy the block into a scratch file `apply_n9.py`, then: `python -B apply_n9.py <worktree root> <path of this file>`.

```python
import os
import sys

ROOT, TEXTS = sys.argv[1], sys.argv[2]
C, T, H, S, O = ("forge/COORDINATOR.md", "forge/TESTING.md", "forge/CLOUD.md", "forge/siblings.md", "forge/rule-origins.md")
D = "forge/product-docs.json"
OWN, PAGES = "forge/project/COORDINATOR.md", "forge/project/PAGES.md"
LEDGERS, CEILING = "forge/specs/recon/carry", 63187

# (file, first words of the line, page that takes it, changes inside the moved line)
MOVES = [
    (C, "- A measuring run or a pilot story", OWN, []),
    (C, "- A measuring run does not stop for the owner", OWN, []),
    (C, "- The factory is run in the target project", OWN, []),
    (C, "- When a measuring run of the factory ends", OWN, []),
    (C, "- Carry-ledger verdicts:", OWN, [("in forge/ci-jobs.json)", "in forge/project/ci-jobs.json)")]),
    (C, "- A diff in `factory/` passes", OWN, []),
    (C, "- A builder task that writes into `factory/`", OWN, []),
    (C, "- A dispatch writing `factory/` code names", OWN, [("row of `forge/budgets.json` counts", "row of `forge/project/budgets.json` counts")]),
    (C, "- A factory CHANGELOG", OWN, []),
    (C, "- The old repository is frozen", OWN, []),
    (C, "- A release copy equals the package", OWN, [("; publication only on the owner's word. (case:", ". (case:"),
                                                   ("B-215 of the old plans/BACKLOG.md, 30.09.2026: ", "")]),
    (T, "   A local `go test` takes", PAGES, [("   A local", "- A local")]),
    (T, "- `score.cell` (C0-4)", PAGES, []),
    (T, "- `arm.masked` (D-124CWD)", PAGES, []),
    (T, "- `collect.hider.text` (L-379JGZ)", PAGES, []),
    (H, "- The container's Go is go1.27.5", PAGES, []),
    (S, "| the description of the product:", PAGES, []),
]

# lines of Package changes that stay general: whole, into Dispatch form, before this line
STAY = ["- A dispatch that asks a builder for more locally", "- A dispatch holds at most one wait loop per round"]
BEFORE = "- A worker returning a DoD-less or manifest-less dispatch"

PAIRS = [
    # ---- forge/COORDINATOR.md: head
    (C, "the Lead and the Architect (forge 2)", "the Lead and the Architect (the forge)"),
    (C, "(case: plan S3, six marks", "(case: six marks"),
    (C, "(by hand: `dispatch.py form`). Worker", "(by hand: `dispatch.py form`); the project's page: `forge/project/COORDINATOR.md`. Worker"),
    (C, "For test-factory work, follow the factory design link in forge/BOOT.md before",
        "For work on the product, follow the design link in forge/BOOT.md (`product_design` in `forge/project/project.json`, if set) before"),
    # Acceptance
    (C, "(case: FH-6111, a worker certified its own work; FH-3055)", "(case: a worker certified its own work)"),
    (C, "the witness run (B18) and the owns check", "the witness run and the owns check"),
    (C, "(case: FH-2093, the old", "(case: the old"),
    (C, "(case: dev1.jsonl:252 and :274, a false", "(case: a false"),
    (C, "its verbatim tail; tool: B18). (case: dev1.jsonl:3655, a build", "its verbatim tail). (case: a build"),
    (C, "(case: dev1.jsonl:5810, a critic", "(case: a critic"),
    (C, "(case: dev1.jsonl:635, critic t-240 found a role-text change closed by code with no live-proof row, fix P11-1)",
        "(case: a critic found a role-text change closed by code with no live-proof row)"),
    (C, "(it reads B18's stored witness; tool: `measure/tools/calibration.py`, builder tasks only)",
        "(it reads the stored witness; tool: the project's `calibration_tool`, builder tasks only; none: the Architect by hand)"),
    (C, "(case: dev1.jsonl:339, an", "(case: an"),
    (C, "(tool: B18 witness field)", "(tool: the witness field)"),
    # Tiers and roles
    (C, "In Russian the two are", "In Russian (`chat_language`: `ru`) the two are"),
    (C, "(case: FR-1140, the", "(case: the"),
    (C, "as a work-list record (B11), critic and designer", "as a work-list record, critic and designer"),
    (C, "work is queued for the Lead as a work-list record (B11).", "work is queued for the Lead as a work-list record."),
    (C, "tool: `measure/tools/calibration.py` prints the models", "tool: the project's `calibration_tool` prints the models"),
    # Escalation and delegation
    (C, "`journal.py rejects <task>` (tool: B18).", "`journal.py rejects <task>`."),
    (C, "(case: FH-1038, the", "(case: the"),
    (C, "(case: retro 810d6a4b, t-10954SDF and t-10964SDF, a blocker", "(case: a blocker"),
    (C, "`--for architect` (B11): a second reject at the Lead's tier (fr:A13), critic-",
        "`--for architect`: a second reject at the Lead's tier, critic-"),
    (C, "(the code task stays open: L-52)", "(the code task stays open)"),
    (C, "(case: W-373; t-9574, four rejects)", "(case: W-373, four rejects)"),
    (C, "tells the owner, in Russian, that calling", "tells the owner, in the project's chat language, that calling"),
    # Delegation and roles
    (C, "tells the owner in Russian, in one line,", "tells the owner in the project's chat language, in one line,"),
    (C, "in the experiment notebook under `measure/runs/`.", "in the project's experiment notebook (the runs folder of its `measure_root`)."),
    (C, "(case: the old forge's S0 ticket snapshot", "(case: the old forge's ticket snapshot"),
    (C, "parent unnoticed, docs/PROJECT_FULL.md of the old forge, section Package change, item 5)", "parent unnoticed)"),
    (C, "(case: dev1.jsonl:5424, a premise measured bare and false; docs/FINDINGS.md F-2 of the old forge)",
        "(case: a premise measured bare and false)"),
    (C, "under `forge/specs/recon/` that", "under forge/specs/recon/ that"),
    (C, "(case: dev1.jsonl:1825, a", "(case: a"),
    # Parallel writers
    (C, "(tools: B14 journal.py and dispatch.py built; B14 rest not built)", "(tools: journal.py and dispatch.py built; the rest not built)"),
    (C, "(the first issue is seeded, `--seed-from`)", "(the first issue: `first_task` or `--seed-from`)"),
    (C, "(a task dispatched before B14 holds none)", "(a task before this check holds none)"),
    (C, "are printed at start (B2);", "are printed at start;"),
    (C, "(`forge/worklist.yaml`, `forge/owner-words.yaml`, journals)", "(`forge/worklist.yaml`, both word registries, journals)"),
    (C, "(done facts; L-118)", "(done facts)"),
    (C, "(case: FH-6064, workers", "(case: workers"),
    (C, "(tool: L-438PKP session_start", "(tool: session_start"),
    (C, "(case: plan S10, B14: six", "(case: six"),
    # Owner's words and questions
    (C, "- Owner away -- she said so,", "- Owner away -- the owner said so,"),
    (C, "gives her, as one list, only what she alone can decide (W-791CWD); her word undoes",
        "gives the owner, as one list, only what the owner alone can decide (W-791CWD); the owner's word undoes"),
    (C, "wait for her: a push or release outside the forge 2 repository, host settings, money, a narrowing of what she asked.",
        "wait for the owner: a push or release outside this repository, host settings, money, a narrowing of what the owner asked."),
    (C, "An unclear requirement stays hers (fr:A8): the part", "An unclear requirement stays the owner's: the part"),
    (C, "A raise of any `forge/budgets.json` ceiling waits for her (code",
        "A raise of any ceiling of `forge/budgets.json` or its twin in `forge/project/` waits for the owner (code"),
    (C, "a question to her stops only", "a question to the owner stops only"),
    (C, "waiting for her word stops", "waiting for the owner's word stops"),
    (C, "(a work-list record, B11)", "(a work-list record)"),
    (C, "in the same acceptance move. (tool: B11 `worklist.py`)", "in the same acceptance move. (tool: `worklist.py`)"),
    (C, "left dissolved in the chat. (tool: B11 `worklist.py`)", "left dissolved in the chat. (tool: `worklist.py`)"),
    (C, "goes to her as a decision", "goes to the owner as a decision"),
    (C, "goes to `forge/archive/`, uncounted", "goes to forge/archive/, uncounted"),
    # Journal, sessions and retro
    (C, "(tool: B18 `--cause` stores", "(tool: `--cause` stores"),
    (C, "measured numbers to `measure/runs/**` with", "measured numbers to the runs folder of the project's `measure_root` (none: the spec) with"),
    (C, "(case: plan record 25.11.2026 19:20, a conclusion", "(case: a conclusion"),
    (C, "not at commit (spec part9 row (a), FH-2102): append-only", "not at commit: append-only"),
    (C, "(tool: B17) (case: FH-5127, an orphaned call is the leftover; plan record 26.11.2026 01:58 section 1)",
        "(tool: session_start.py) (case: an orphaned call is the leftover)"),
    (C, "(tool: B17 (f))", "(tool: budget.py)"),
    # headings whose lines moved, Cost, Release
    (C, "## Measuring runs\n", "## Measuring runs\n- See the project\'s page.\n"),
    (C, "## Package changes\n", "## Package changes\n- See the project\'s page.\n"),
    (C, "a complete row in `forge/mechanisms.json` (id,", "a complete row in `forge/mechanisms.json` or its twin in `forge/project/` (id,"),
    (C, "\n\n## Package changes\n", "\n- Carry verdicts: the project's page.\n\n## Package changes\n"),
    (C, "(case: critic t-9191, six", "(case: six"),
    (C, "## Release\n", "## Release\n- Publication only on the owner's word. See the project's page.\n"),
    # Dispatch form
    (C, "`dispatch.py new --card <id>`, B15;", "`dispatch.py new --card <id>` where `carry_ledgers` is set;"),
    (C, "and `duties:` (tool: B18).", "and `duties:`."),
    (C, "(`code` of `forge/product-docs.json`)", "(`code` of the project's `docs_data`)"),
    (C, "(case: t-11169JHC, Architect's", "(case: Architect's"),
    (C, "(case: dev1.jsonl:1120, a DoD line silent on an edge; t-896, 65", "(case: a DoD line silent on an edge; 65"),
    (C, "(case: t-10994AQF, five", "(case: five"),
    (C, "a `factory/` builder's with no `otherwise:` (factory/RULES.md, Every choice has an otherwise);",
        "a product builder's with no `otherwise:` (the project's `product_rules`);"),

    # ---- forge/TESTING.md
    (T, "# Testing rules of forge 2", "# Testing rules of the forge"),
    (T, "Card C1-6 (amended by B8). Rule text for workers; each rule is stated once.", "Rule text for workers, each rule stated once."),
    (T, "`forge/hooks/`, `factory/tools/`, `factory/hooks/`, `factory/cmd/`, `measure/tools/`. Rule",
        "`forge/hooks/` and the folders of the project's own tools\n   (the rows `rule-code` of `code` in `forge/project/project.json`, those under `forge/` aside). Rule"),
    (T, "(e.g. A1's wall", "(e.g. a run's wall"),
    (T, "(a `W-` record once B3's registry exists)", "(a `W-` record)"),
    (T, "The job list is `forge/ci-jobs.json` and nowhere else:", "The job list is `forge/ci-jobs.json` with its twin in `forge/project/` and nowhere else:"),
    (T, "`.github/workflows/ci.yml` nor", ".github/workflows/ci.yml nor"),
    (T, "the Lead adds a line):", "the Lead adds a line; those of the project's own tools stand in forge/project/PAGES.md, where it exists):"),
    (T, "`worklist.unclosed_cards` (L-438PKP):", "`worklist.unclosed_cards`:"),
    (T, "`tlc.problems` (L-677NVY):", "`tlc.problems`:"),
    (T, "`replay.trace_problems` (L-677NVY):", "`replay.trace_problems`:"),
    (T, "`worklist.named_and_left` (t-11225CWD):", "`worklist.named_and_left`:"),

    # ---- forge/CLOUD.md
    (H, "sessions of 24.12.2026 (retros 8de61ba2, 810d6a4b, 0d704ee3, bbaf1360, a97e646a);", "sessions of 24.12.2026;"),
    (H, "and what a cloud start needs.", "and what a cloud start needs. What only the project's own tools meet there stands in forge/project/PAGES.md, where it exists."),
    (H, "(case: L-696CWD; the decision lists of pull requests 317, 318 and 332 each say their cloud session, started for a Lead's track, ran on the Architect's model)",
        "(case: the decision lists of three pull requests each say their cloud session, started for a Lead's track, ran on the Architect's model)"),
    (H, "(case: L-700VTL, 27.12.2026: a card", "(case: 27.12.2026: a card"),
    (H, "was seen; L-684YTF, the same day:", "was seen; the same day:"),
    (H, "in a turn the owner wrote on her computer,", "in a turn the owner wrote on the owner's computer,"),
    (H, "only when she is there to click it. (case: retro 2cf7c849; W-811CWD, a card left while she slept)",
        "only when the owner is there to click it. (case: W-811CWD, a card left while the owner slept)"),
    (H, "`suppress`, `universality` and `crap` print", "`suppress` and `crap` print"),
    (H, "(case: L-696CWD, 27.12.2026: with", "(case: 27.12.2026: with"),
    (H, "(case: retro e4563ded, on branch `claude/tender-brown-izhd57`: the call", "(case: the call"),
    (H, "`forge/tools/memory.py find` is refused (no memory archive", "`forge/tools/memory.py find` has no conversations to read (no memory archive"),
    (H, "(`C:/QAFactory/...`)", "(`C:/...`)"),
    (H, "cannot merge `forge/worklist.yaml` or `forge/owner-words.yaml` (their", "cannot merge `forge/worklist.yaml`, `forge/owner-words.yaml` or `forge/forge-words.yaml` (their"),
    (H, "in order (retro 0d704ee3).", "in order."),
    (H, "(case: retro 55f0ecdc, seen before its first push; the sessions of retros bd3b7f8f and 342d3ce6 pushed several branches)",
        "(case: one session saw it before its first push; two others pushed several branches)"),
    (H, "judge the newest head only. (case: retros de1888d4 and dadaf881)", "judge the newest head only."),
    (H, "is not one. (case: retro bd3b7f8f, pull requests 280 and 285)", "is not one."),
    (H, "(case: retro 342d3ce6, ten", "(case: ten"),
    (H, "(case: retro b5dfe9e5; nothing", "(case: nothing"),
    (H, "the push sends the old one. (case: retro b5dfe9e5)", "the push sends the old one."),
    (H, "before its push. (case: retro 342d3ce6, pull request 269)", "before its push."),

    # ---- forge/siblings.md
    (S, "a caught case (plan 3.8):", "a caught case:"),
    (S, "one road for one action (old SIBLING_MAP axis 34) |", "one road for one action |"),
    (S, "| C:/QAFactory/forge-repo/logs/journal/dev1.jsonl:4721 (a hook loaded its own copy, a second road split the verdict; calibration row 42) |",
        "| a hook loaded its own copy, a second road split the verdict |"),
    (S, "carry: FR-103\n\n", ""),
    (S, "| document | kept true by |\n|---|---|\n",
        "| document | kept true by |\n|---|---|\n| the project's own main documents | their rows stand in forge/project/PAGES.md, where it exists, under this heading |\n"),

    # ---- forge/product-docs.json: the live texts
    (D, '"forge/COORDINATOR.md", "forge/FACTORY.md"]', '"forge/COORDINATOR.md", "forge/project/COORDINATOR.md", "forge/project/PAGES.md", "forge/FACTORY.md"]'),

    # ---- forge/rule-origins.md: the head and the title section
    (O, "pointer-only cases of `CLAUDE.md`,", "pointer-only cases of `CLAUDE.md`, `forge/TESTING.md`, `forge/CLOUD.md`, `forge/siblings.md`,"),
    (O, "the Lead and the Architect (forge 2)", "the Lead and the Architect (the forge)"),
    (O, '- "For test-factory work, follow the" (case: plan 8)', '- "Read at every session start" (case: plan S3)\n- "For work on the product, follow" (case: plan 8)'),
    # Acceptance
    (O, "(case: FH-4045, FH-4046)", "(case: FH-4045, FH-4046; B18)"),
    (O, "(case: old rules 1096, 1101, 1102)\n", """(case: old rules 1096, 1101, 1102)
- "Acceptance comes only from a" (case: FH-6111, FH-3055)
- "A test that fails only" (case: FH-2093)
- "A scout digest is accepted" (case: dev1.jsonl:252, dev1.jsonl:274)
- "A builder hand-back is accepted" (case: dev1.jsonl:3655; B18)
- "An independent critic review before" (case: dev1.jsonl:5810)
- "A fix to a role's" (case: dev1.jsonl:635, critic t-240, fix P11-1)
- "The Lead's own acceptance is" (case: dev1.jsonl:339; B18)
- "The CI canon on the" (case: B18)
"""),
    # Tiers and roles
    (O, "(case: old rule 1056)\n", """(case: old rule 1056)
- "Two coordinator roles, one per" (case: FR-1140)
- "A refusal, outage or switch" (case: B11)
- "A session's tier is the" (case: B11)
"""),
    # Escalation and delegation
    (O, "(case: old rule 1047, returned by the owner 26.11.2026)", "(case: old rule 1047, returned by the owner 26.11.2026; FH-1038; B18)"),
    (O, "when the ceiling is 2, W-189)", "when the ceiling is 2, W-189; L-52)"),
    (O, "architect queue; old rule 1053)", "architect queue; old rule 1053; fr:A13; B11)"),
    (O, "(case: old rule 2025)\n", """(case: old rule 2025)
- "When the Lead itself applies" (case: retro 810d6a4b, t-10954SDF and t-10964SDF)
- "A card that reaches the" (case: t-9574)
"""),
    # Delegation and roles
    (O, "(case: old rule 2026)", "(case: old rule 2026; dev1.jsonl:5424; docs/FINDINGS.md F-2 of the old forge)"),
    (O, "(case: old rules 1067-1071, 1073, 1074, 1075)\n", """(case: old rules 1067-1071, 1073, 1074, 1075; dev1.jsonl:1825)
- "A step that code takes" (case: the old forge's S0; docs/PROJECT_FULL.md of the old forge, section Package change, item 5)
"""),
    # Parallel writers
    (O, "plan record 25.11.2026 23:50 point 4)", "plan record 25.11.2026 23:50 point 4; FH-6064; L-118; B14, B2)"),
    (O, "(case: old rule 2071)\n", '(case: old rule 2071; L-438PKP)\n- "A session that writes in" (case: plan S10, B14)\n'),
    # Owner's words and questions
    (O, '- "Owner away -- she said so," (case: W-92, B-forge-7; fr:E6)', '- "Owner away -- the owner said" (case: W-92, B-forge-7; fr:E6; fr:A8)'),
    (O, "(case: plan record 25.11.2026 19:20, B3)", "(case: plan record 25.11.2026 19:20, B3, B11)"),
    (O, '- "A task, idea, bug or" (case: plan record 25.11.2026 22:20)', '- "A task, idea, bug or" (case: plan record 25.11.2026 22:20; B11)'),
    (O, "(case: old rule 1080)", "(case: old rule 1080; B11)"),
    # Journal, sessions and retro
    (O, "(case: old rules 1117, 1119, 1125)", "(case: old rules 1117, 1119, 1125; B18)"),
    (O, "(case: old rule 1129)", "(case: old rule 1129; spec part9 row (a), FH-2102)"),
    (O, "(case: old rule 1133)\n", """(case: old rule 1133)
- "On a trigger -- the person's" (case: plan record 25.11.2026 19:20)
- "An `old processes:` row marked" (case: FH-5127; plan record 26.11.2026 01:58 section 1; B17)
- "A `hung?:` row is checked" (case: B17 (f))
"""),
    # Cost, Package changes, Release, Dispatch form
    (O, "(case: old rule 1078, returned by the owner 26.11.2026)", "(case: old rule 1078, returned by the owner 26.11.2026; critic t-9191)"),
    (O, '- "A dispatch that asks a" (case: old rules 2018, 2072)\n', ""),
    (O, '(case: owner, "v novyj", old rule 254)\n', '(case: owner, "v novyj", old rule 254)\n- "A release copy equals the" (case: B-215 of the old plans/BACKLOG.md, 30.09.2026)\n'),
    (O, "refused for a missing `designer:` line)", "refused for a missing `designer:` line; B15, B18)"),
    (O, "(case: old rules 46, 48, 50)", "(case: old rules 46, 48, 50; factory/RULES.md, Every choice has an otherwise)"),
    # the last notes of Dispatch form, then the sections of the three pages that had none
    (O, "(case: old rule 40)\n", """(case: old rule 40)
- "A dispatch that asks a" (case: old rules 2018, 2072)
- "A builder dispatch on product" (case: t-11169JHC)
- "A spec names its edges:" (case: dev1.jsonl:1120; t-896)
- "A statement for code that" (case: t-10994AQF)

## forge/TESTING.md::Testing rules of the forge

- "Rule text for workers, each" (case: C1-6, amended by B8)
- "Layers. Three, no fourth: stories" (case: the wall of A1)
- "`expected from:` names where the" (case: B3)
- "`worklist.unclosed_cards`" (case: L-438PKP)
- "`tlc.problems`" (case: L-677NVY)
- "`replay.trace_problems`" (case: L-677NVY)
- "`worklist.named_and_left`" (case: t-11225CWD)

## forge/CLOUD.md::forge/CLOUD.md -- a coordinator's start on a cloud host

- "Read by the Lead or" (case: retros 8de61ba2, 810d6a4b, 0d704ee3, bbaf1360, a97e646a)

## forge/CLOUD.md::Before the start

- "For Lead-class work name the" (case: L-696CWD; pull requests 317, 318 and 332)
- "A cloud session sees only" (case: L-700VTL, L-684YTF)
- "The app refused a cloud" (case: retro 2cf7c849)

## forge/CLOUD.md::Role and acceptance

- "The session reads its role" (case: L-696CWD; retro e4563ded, on branch claude/tender-brown-izhd57)

## forge/CLOUD.md::Work list and pull requests

- "A work-list change travels in" (case: retro 0d704ee3)
- "The host may let a" (case: retros 55f0ecdc, bd3b7f8f and 342d3ce6)
- "A push to a pull" (case: retros de1888d4 and dadaf881)
- "GitHub marks a pull request" (case: retro bd3b7f8f, pull requests 280 and 285)
- "The host refused a cloud" (case: retro 342d3ce6)
- "The host's rules forbid a" (case: retro b5dfe9e5)
- "Join a commit and its" (case: retro b5dfe9e5)
- "A builder's branch that adds" (case: retro 342d3ce6, pull request 269)

## forge/siblings.md::Siblings: the symmetry map

carry: FR-103
- "An axis is born only" (case: plan 3.8)
- "1 one road for one" (case: old SIBLING_MAP axis 34, calibration row 42; dev1.jsonl:4721)
"""),
]

# two titles inside the carry ledgers: 15 and 4 places
TITLES = [("forge/TESTING.md::Testing rules of forge 2", "forge/TESTING.md::Testing rules of the forge", 15),
          ("rules of the Lead and the Architect (forge 2)", "rules of the Lead and the Architect (the forge)", 4)]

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
if sorted(new_pages) != sorted((OWN, PAGES)):
    stop("page blocks: %s" % sorted(new_pages))
for rel in new_pages:
    if os.path.lexists(os.path.join(ROOT, rel)):
        stop("%s exists already" % rel)

if not os.path.isfile(os.path.join(ROOT, "forge/project/budgets.json")):
    stop("forge/project/budgets.json is absent: N8 has not landed")

for rel, start, page, edits in MOVES:
    line = moved = line_of(rel, start)
    for old, new in edits:
        moved = swap(moved, old, new, rel + ", moved line")
    if moved not in new_pages[page].split("\n"):
        stop("%s: the block of %s holds another text than this line:\n%s" % (rel, page, moved))
    docs[rel] = swap(get(rel), line + "\n", "", rel)
for start in STAY:
    line = line_of(C, start)
    docs[C] = swap(swap(get(C), line + "\n", "", C), "\n" + BEFORE, "\n" + line + "\n" + BEFORE, C)
for rel, old, new in PAIRS:
    docs[rel] = swap(get(rel), old, new, rel)

names = [LEDGERS + "/" + name for name in sorted(os.listdir(os.path.join(ROOT, LEDGERS))) if name.endswith(".md")]
for old, new, due in TITLES:
    seen = sum(get(rel).count(old) for rel in names)
    if seen != due:
        stop("ledgers: %d places, %d expected: %s" % (seen, due, old))
    for rel in names:
        docs[rel] = get(rel).replace(old, new)

boot = os.path.getsize(os.path.join(ROOT, "forge/BOOT.md"))
sizes = [len(text.encode("utf-8")) for text in (get(C), new_pages[OWN])]
print("bytes: COORDINATOR %d + project page %d + BOOT %d = %d of %d" % (sizes[0], sizes[1], boot, sum(sizes) + boot, CEILING))
if sum(sizes) + boot > CEILING:
    stop("over the ceiling of rules_coordinator")
if get(C).split("\n## ")[-1].split("\n")[0] != "Dispatch form":
    stop("Dispatch form is not the last section")

docs.update(new_pages)
for rel, text in docs.items():
    with open(os.path.join(ROOT, rel), "w", encoding="utf-8", newline="") as handle:
        handle.write(text.replace("\n", ends.get(rel, "\n")))
print("written: %d pairs, %d lines moved, %d files" % (len(PAIRS), len(MOVES) + len(STAY), len(docs)))
```

`docs` holds every ledger the script read, so untouched ledgers are written back byte for byte; `git status --short` shows only the changed ones. A file with mixed line ends would be levelled: `git diff --stat` shows it, and the builder stops.

## 2. The two new pages, whole

~~~page forge/project/COORDINATOR.md
# The project's own rules for the coordinator

Read whole with forge/COORDINATOR.md.

## Measuring runs
- A measuring run or a pilot story between releases starts on a fresh package: before its first request `python -B forge/tools/factory_build.py package <its card's package folder>` is run in the run's tree (a non-zero exit: no run) and its digest line stands in the hand-back (C1-8).
- A measuring run does not stop for the owner: the operator answers from the ticket and the project's `measure/<project>/answers/` files (not built: C0-2, C0-3), takes the most conservative reading, marks it as its own answer, never passes it off as the owner's word, and gives the same answer to every later run.
- The factory is run in the target project (now the MyBooks stand), never in this repository, and only by this repository's `factory/`. A comparison run leaves no traces in the project.
- When a measuring run of the factory ends, its operator reads calibration rows K18 and K19 over the free records of all its projects and writes one line `K18: ...` and one line `K19: ...` into the run's `measure/runs/<date>-<run>/README.md`, made when absent, zeros included. (discipline; detector: the weekly reading of those rows)

## Cost of a mechanism and carry verdicts
- Carry-ledger verdicts: an inventory performer writes `carried`, `carried-differently`, `not-found`, and `dropped` only as a copy of a drop already in the spec (`decider: spec <key>`); the Lead opens every spec line such a row cites; a spec that states the opposite of the old thing is `not-found`, `note: opposite: <spec key>`, for the Architect; the Architect or the Lead writes `dropped` and `waits-owner`; her answer makes the verdict (`decider: owner W-<n>`). (tool: B15 `carry.py`; its CI row is `carry` in forge/project/ci-jobs.json)

## Package changes
- A diff in `factory/` passes `factory/RULES.md` by every heading it touches: an inapplicable heading is one line, an applicable rule one line of fact; the builder writes the pass in the report, the critic checks the answers and, by sampling, the negative claims. Edits to plans, specs and other forge documents pass without it.
- A builder task that writes into `factory/` carries `factory/RULES.md` whole in its `given`; a summary or index is a reminder for the coordinator, never a replacement of the rule text for whoever writes code; a critic task (diff or plan) touching `factory/` carries `factory/RULES.md` and the frame spec in its `given`; a designer task drafting a factory node carries `factory/RULES.md`, and a card or a dispatch writing `factory/` carries its `project differs:` and `free agent:` answers (factory/RULES.md, Universality across projects).
- A dispatch writing `factory/` code names the card's estimate of nonblank code lines (`estimate: <n>`: D-52HOU gives C4-1 1,600, C4-3 1,100, C3-1 900, C4-5 800; another card: the Lead's own, counted as designer.md says, or `none`); the lines written are the nonblank ones the branch adds in the files the `factory_code` row of `forge/project/budgets.json` counts, removed lines not subtracted (W-571PGG; command: builder.md); over 2x the estimate, before accept, a critic or the Lead audits for duplicates, unneeded tests and code, cut in a fix round, never a question to the owner (W-625LOQ); `factory_code` is measured, no ceiling (W-389). (discipline; detector: the builder's report line, lines written against `estimate:`)
- A factory CHANGELOG, once the factory keeps one, is kept as fragments, one file per change, so parallel writers never edit one file. (discipline; no detector)

## Release
- The old repository is frozen since 25.11.2026 and is not pushed any more.
- A release copy equals the package with deletions mirrored; the release fingerprint is checked last; no package update while a request's step runs (discipline; no detector; between steps a request continues on the new package, factory/RULES.md Universality across projects). (case: a critic found that a copy over the release would keep the split-away test_story_run.py, which would time out in its selftest)
~~~

~~~page forge/project/PAGES.md
# The project's own lines of the forge's other pages

Read with the page each heading names; the headings are those of that page.

## Testing rules of the forge

forge/TESTING.md, item 7:
- A local `go test` takes `-count=1`: without it the go command stats every file a test opened, for the key of its result cache; on the owner's Windows machine two runs of the factory's `free` package passed 30 minutes, with it they took 180 to 270 seconds (local Lead, 28.12.2026).

forge/TESTING.md, Layer-3 functions of the project's own tools (the same rule: one table each; the Lead adds a line):
- `score.cell` (C0-4): class by confirmed by credit by verdict by the presence of a text; rows by those combinations.
- `arm.masked` (D-124CWD): one line of an example environment file by address form, key form, quoting, run-on lines and host form; rows by those combinations.
- `collect.hider.text` (L-379JGZ): one string by place form, name length and script, neighbours and labels; rows by those combinations.

## First command

forge/CLOUD.md, the line on the local gates:
- `universality` prints `not judged here` on the container's `python` too (measured).

## What the host lacks

forge/CLOUD.md:
- The container's Go is go1.27.5, the factory's is go1.26.12 (`factory/go.mod`; measured 25.12.2026): put `GOTOOLCHAIN=go1.26.12` before `factory_build.py package`, in a worker's dispatch too (`dispatch.py new` prints it on a cloud host when the owns hold Go). Run `go_checks.py` without it: with it `go_checks.py dead` cannot judge (exit 2). (case: retro fc15f60e)

## Main documents and who keeps them true

forge/siblings.md, the register; a row enters by the owner's word:

| document | kept true by |
|---|---|
| the description of the product: the pages the data file `forge/product-docs.json` names (W-849DJU, W-852DJU) | the skill `product-docs`: upkeep with each change, the sweep after a change of the idea; read by calibration row K24 |
~~~

## 3. The lines the commit owes

Into the commit message as they stand, one per line, no line of the builder's own. Each sentence below loses a number or most of its words with its pointer; no owner's word is needed for this kind.

~~~
rule-reworded: "the witness run (B18) and the owns check" -- "the witness run and the owns check"
rule-reworded: "it reads B18's stored witness" -- "it reads the stored witness"
rule-reworded: "as a work-list record (B11), critic and designer" -- "as a work-list record, critic and designer"
rule-reworded: "Lead-class work is queued for the Lead as a work-list record (B11)" -- "Lead-class work is queued for the Lead as a work-list record"
rule-reworded: "a second reject at the Lead's tier (fr:A13)" -- "a second reject at the Lead's tier, critic- and designer-class work included"
rule-reworded: "the code task stays open: L-52" -- "under its own task id (the code task stays open)"
rule-reworded: "B14 rest not built" -- "the rest not built): (1) a task id is issued"
rule-reworded: "the neighbours are printed at start (B2)" -- "the neighbours are printed at start"
rule-reworded: "a push or release outside the forge 2 repository" -- "a push or release outside this repository"
rule-reworded: "An unclear requirement stays hers (fr:A8)" -- "An unclear requirement stays the owner's"
rule-reworded: "owner decision needed: yes (a work-list record, B11)" -- "owner decision needed: yes (a work-list record)"
rule-reworded: "not at commit (spec part9 row (a), FH-2102)" -- "not at commit: append-only"
rule-reworded: "printed by dispatch.py new --card <id>, B15" -- "printed by dispatch.py new --card <id> where carry_ledgers is set"
rule-reworded: "Card C1-6 (amended by B8)" -- "Rule text for workers, each rule stated once"
rule-reworded: "Tool code only: files under" -- "and the folders of the project's own tools"
rule-reworded: "A1's wall minus test intervals" -- "a run's wall minus test intervals"
rule-reworded: "a W- record once B3's registry exists" -- "quoted with its carrier (a W- record)"
rule-reworded: "worklist.unclosed_cards (L-438PKP)" -- "worklist.unclosed_cards: the join of a dispatch's node"
rule-reworded: "tlc.problems (L-677NVY)" -- "tlc.problems: a run's kind by TLC's exit"
rule-reworded: "replay.trace_problems (L-677NVY)" -- "replay.trace_problems: a trace object by step kind"
rule-reworded: "worklist.named_and_left (t-11225CWD)" -- "worklist.named_and_left: one card by its state"
rule-reworded: "born only from a caught case (plan 3.8)" -- "born only from a caught case: a defect"
rule-reworded: "one road for one action (old SIBLING_MAP axis 34)" -- "a hook loaded its own copy, a second road split the verdict |"
rule-reworded: "calibration row 42" -- "a second writer of one store | a hook loaded its own copy"
~~~

Twenty-four. What the tool prints beside them is in section 4 of the spec.
