# N10b, second file: the texts of the skills (L-705ZSB, t-11310ZSB)

Read with `forge/specs/20261228-forge-standalone-n10b-skills-spec.md`. The builder types nothing: the script of section 1 applies every pair, takes out every `carry:` line and adds the two blocks of section 2 at the end of their pages. It writes only after every check has passed.

## 1. The script

N9's script with its own lists. Copy the block into a scratch file `apply_n10b.py`, then: `python -B apply_n10b.py <worktree root> <path of this file>`.

```python
import os
import sys

ROOT, TEXTS = sys.argv[1], sys.argv[2]
B, E, G, V, D, H, R = (".claude/skills/%s/SKILL.md" % name for name in (
    "boot-diet", "evidence", "idea-goal", "other-vendor", "product-docs", "session-handoff", "session-retro"))
SKILLS = (B, E, G, V, D, H, R)
O, PAGES = "forge/rule-origins.md", "forge/project/PAGES.md"

# whole lines that leave a skill and stand in the block of rule-origins.md
CARRY = [
    (B, "carry: FS-7, FS-31"),
    (B, "carry: FS-27, FS-28, FS-42"),
    (B, "carry: FS-22, FS-23"),
    (B, "carry: FS-32"),
    (B, "carry: FS-37, FS-38, FS-39, FS-45, FS-48"),
    (H, "carry: FS-138, FS-141"),
    (H, "carry: FS-143"),
    (H, "carry: FS-145, FS-146"),
    (H, "carry: FS-149"),
    (H, "carry: FS-158"),
    (H, "carry: FS-161"),
    (H, "carry: FS-163, FS-164, FS-165"),
    (R, "carry: FS-188"),
    (R, "carry: FS-191, FS-193"),
    (R, "carry: FS-194, FS-195"),
    (R, "carry: FS-196"),
    (R, "carry: FS-204, FS-205, FS-206"),
]

PAIRS = [
    # ---- boot-diet
    (B, "forge/COORDINATOR.md, forge/BOOT.md) are read by every",
        "forge/COORDINATOR.md, forge/BOOT.md, and COORDINATOR.md and ROLES.md of forge/project/) are read by every"),
    (B, "tool: B11 `worklist.py`", "tool: `worklist.py`"),
    (B, "a ceiling in forge/budgets.json goes up only", "a ceiling in forge/budgets.json or its twin in forge/project/ goes up only"),
    (B, "(forge/carriers.json: spec,", "(forge/carriers.json and its twin in forge/project/: spec,"),
    (B, "moves to a carrier of forge/carriers.json, with", "moves to a carrier of forge/carriers.json or its twin, with"),
    (B, "the `refs` job (B13) runs", "the `refs` job runs"),
    (B, "in `path_scan` of forge/refs.json)", "in `path_scan` of forge/refs.json and its twin)"),
    (B, "(the `refs` job, B13, checks that keys", "(the `refs` job checks that keys"),

    # ---- evidence
    (E, "They are what PR 102 proposed", "They are what one pull request proposed"),
    (E, "what was left out: `forge/specs/reports/20261214-adaptive-workflow-comparison.md`. Origin:",
        "what was left out stays in the forge's own repository. Origin:"),
    (E, "Before a design or an estimate of a new idea, ask:\n",
        "Before a design or an estimate of a new idea, ask which spikes could run before the task, and for each its question, how the\n"
        "answer changes the decision and its budget; in Russian where `chat_language` of\n"
        "`forge/project/project.json` is `ru`:\n"),
    (E, "only by her word (", "only by the owner's word ("),
    (E, "(her values over an agent's)", "(the owner's values over an agent's)"),

    # ---- idea-goal
    (G, "written in Russian in plain words: the owner reads",
        "written in the project's chat language (`chat_language` in `forge/project/project.json`) in plain words: the owner reads"),
    (G, "(CLAUDE.md, the dispatch form)", "(forge/COORDINATOR.md, Dispatch form)"),
    (G, "after her yes the same file", "after the owner's yes the same file"),
    (G, "for other factories the owner named", "for other products the owner named"),
    (G, "the frame invariants in `forge/specs/`, forge/PRINCIPLES.md and factory/RULES.md: questions",
        "the frame invariants in `forge/specs/` (where the project has a frame spec), forge/PRINCIPLES.md, "
        "forge/project/PRINCIPLES.md and the project's `product_rules`: questions"),
    (G, "BEFORE any design; her dated answers", "BEFORE any design; the owner's dated answers"),
    (G, "shown to the owner; her yes recorded", "shown to the owner; the owner's yes recorded"),
    (G, "the principles (P-n) and the factory rules (FR-n) the plan touches",
        "the principles (P-n, both files) and the product's rules (the ids of its `product_rules`) the plan touches"),
    (G, "synonyms, in Russian and in English.", "synonyms, in the project's chat language (`--ru`; `--ru none` when that is English) and in English."),
    (G, "6. After her yes: write her dated answers;", "6. After the owner's yes: write the owner's dated answers;"),
    (G, "data file and, after her yes, its overview", "data file and, after the owner's yes, its overview"),
    (G, "(CLAUDE.md hygiene pt. 6)", "(CLAUDE.md, Worker duties)"),
    (G, "a practice that contradicts her word\n   is listed as a mismatch question to her, not adopted.",
        "a practice that contradicts the owner's word\n   is listed as a mismatch question to the owner, not adopted."),
    (G, "the variety walk in the frame, \"not touched\"", "the variety walk in the frame (none without a frame spec), \"not touched\""),
    (G, "only what she alone\n", "only what the owner alone\n"),
    (G, "The document is written in Russian for the owner; only these section names are quoted here, the lines under them are\n"
        "described in English and written in Russian.",
        "The document is written in the project's chat language for the owner; only these section names are quoted here (in Russian;\n"
        "another chat language translates them, all but the label `Память:`), the lines under them are described in English and\n"
        "written in that language."),
    (G, "reads in plain Russian without codes", "reads in plain words of the chat language, without codes"),

    # ---- other-vendor
    (V, "under her condition W-853YTF", "under the condition W-853YTF"),
    (V, "one measurement, `measure/runs/20261226-cross-vendor-critic/README.md`. On one",
        "one measurement, made in the forge's own repository. On one"),
    (V, "that stood in main (L-687VTL); a blind", "that stood in main; a blind"),
    (V, "of the weekly window (README, Price).", "of the weekly window."),
    (V, "need her word (six", "need the owner's word (six"),
    (V, "her Codex limits are small,\nW-798CWD, and the exam shares them). Until she answers,",
        "the owner's Codex limits are small,\n"
        "W-798CWD, and the project's exam of its roles, where it has one, shares them). Until the owner answers,"),
    (V, "named to her when her word to publish is asked. The last release's diff was",
        "named to the owner when the word to publish is asked. One release's diff was"),
    (V, "through the exam's adapter `measure/tools/codex_arm.py`, on the model",
        "through the project's adapter (`other_vendor_adapter` in `forge/project/project.json`), on the model"),
    (V, "binds, in the exam home: the sandbox", "binds, in the home that adapter is signed in to (the exam home): the sandbox"),
    (V, "its arguments: the pinned program of the adapter's spec (`forge/specs/20261224-codex-exam-adapter-spec.md`, G2)\n"
        "   and the signed-in exam home the README names (How the Codex critic was run).",
        "its arguments; which ones: the adapter's own documents, and forge/project/PAGES.md, where it exists."),
    (V, "- After exit 4, exit 5 or a traceback",
        "- A project with no adapter (`other_vendor_adapter` is `null`) runs none: the command says so and exits 2, and the step\n"
        "  leaves the line above with that reason.\n- After exit 4, exit 5 or a traceback"),
    (V, "(case: t-11115JHC, accepted 26.12.2026", "(case: a diff accepted 26.12.2026"),
    (V, "`defect_found` of 26.12.2026, L-687VTL)", "`defect_found` of 26.12.2026)"),

    # ---- product-docs
    (D, "The idea and its six success numbers:\n`forge/specs/20261226-product-docs-plan.md`. What worked, what failed and what it cost:\n"
        "`forge/specs/recon/20261227-docs-first-pass-notes.md`; read its Lessons before procedure A.",
        "What a first pass taught the project stands\nin forge/project/PAGES.md, where it exists; read it before procedure A."),
    (D, "stands in ONE file, `forge/product-docs.json`: built",
        "stands in ONE file, the one the key `docs_data` of `forge/project/project.json` names: built"),
    (D, "holds the commands and exits; the keys:\n`forge/specs/20261227-product-docs-tool-spec.md`).",
        "holds the commands, the exits and\nthe keys of that file). While `docs_data` is `null` the tool judges nothing: "
        "whoever writes the data file writes\nits path there."),
    (D, "as a work-list record for her. Until she answers,", "as a work-list record for the owner. Until the owner answers,"),
    (D, "scores it into `measure/runs/`.", "scores it into the runs folder of the project's `measure_root` (none: the map of step 3)."),
    (D, "only the owner can answer goes to her.", "only the owner can answer goes to the owner."),
    (D, "not commits (success number 4 of the plan): a commit", "not commits: a commit"),
    (D, "(retro dadaf881: 302 places", "(302 places"),

    # ---- session-handoff
    (H, "touched (forge 2, its worktrees,", "touched (this repository, its worktrees,"),
    (H, "in the measured project \"A comparison run leaves no traces in the project\" (forge/COORDINATOR.md, Measuring runs), so it gets no commit.",
        "which repo gets no commit at all: forge/project/PAGES.md, where it exists."),
    (H, "(tool: `python -B measure/tools/calibration.py --since <session start> journal` lists the builder accepts with no critic, of every session;",
        "(tool: the project's `calibration_tool` (a key of `forge/project/project.json`), run as `python -B <calibration_tool> --since <session start> journal`, lists the builder "
        "accepts with no critic, of every session (none: by hand);"),
    (H, "is in its carrier (forge/carriers.json),", "is in its carrier (forge/carriers.json or its twin in forge/project/),"),
    (H, "(the `refs` job, B13, checks the backticked", "(the `refs` job checks the backticked"),
    (H, "is started detached (old forge docs/RUNBOOK.md 9.8).", "is started detached."),
    (H, "the closing message to her names it.", "the closing message to the owner names it."),

    # ---- session-retro
    (R, "where the forge or the factory can be optimised. Counts", "where the forge or the product can be optimised. Counts"),
    (R, "where the forge or the factory can be optimised.\nThe reasons", "where the forge or the product can be optimised.\nThe reasons"),
    (R, "(case: L-106, the owner's question", "(case: the owner's question"),
    (R, "no money figures (P18).", "no money figures."),
    (R, "the session's chat, Russian or English.", "the session's chat, the project's `chat_language` (a key of `forge/project/project.json`) or English."),
    (R, "by class of the factory or the forge,", "by class of the product or the forge,"),
    (R, "left unanswered go to her in one list", "left unanswered go to the owner in one list"),

    # ---- forge/rule-origins.md: the head
    (O, "`.claude/agents/*.md`. Readers:", "`.claude/agents/*.md`, and of the skills `.claude/skills/*/SKILL.md`. Readers:"),
]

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


def size(rel):
    raw = [line.encode("utf-8") for line in get(rel).split("\n")]
    return sum(len(line) + 1 for line in raw) - 1, sum(len(line) > 200 for line in raw)


fence = "~" * 3
with open(TEXTS, encoding="utf-8") as handle:
    parts = handle.read().split("\n" + fence + "page ")[1:]
blocks = {part.split("\n", 1)[0]: part.split("\n", 1)[1].split("\n" + fence)[0] + "\n" for part in parts}
if sorted(blocks) != sorted((O, PAGES)):
    stop("page blocks: %s" % sorted(blocks))
if not os.path.isfile(os.path.join(ROOT, PAGES)):
    stop("%s is absent: N9 has not landed" % PAGES)
for rel, key, node in (("forge/tools/other_vendor.py", "other_vendor_adapter", "N3"), ("forge/tools/product_docs.py", "docs_data", "N5")):
    with open(os.path.join(ROOT, rel), encoding="utf-8") as handle:
        if key not in handle.read():
            stop("%s does not name the key %s: %s has not landed" % (rel, key, node))
for rel in blocks:
    held = set(get(rel).split("\n")) & {line for line in blocks[rel].split("\n") if line.startswith("## ")}
    if held:
        stop("%s holds already: %s" % (rel, sorted(held)))
    if not get(rel).endswith("\n"):
        stop("%s: no line end at the end of the file" % rel)

before = {rel: size(rel) for rel in SKILLS}
for rel, line in CARRY:
    if line not in blocks[O].split("\n"):
        stop("the block of %s lacks: %s" % (O, line))
    docs[rel] = swap(get(rel), "\n" + line + "\n", "\n", rel)
for rel, old, new in PAIRS:
    docs[rel] = swap(get(rel), old, new, rel)
for rel in blocks:
    docs[rel] = get(rel) + "\n" + blocks[rel]

for rel in SKILLS:
    after = size(rel)
    print("%s: bytes %d -> %d, lines over 200 bytes %d -> %d" % (rel, before[rel][0], after[0], before[rel][1], after[1]))
    if after[1] > before[rel][1]:
        stop("%s: a line grew over 200 bytes" % rel)
print("skills: bytes %d -> %d" % (sum(b for b, _ in before.values()), sum(size(rel)[0] for rel in SKILLS)))

for rel, text in docs.items():
    with open(os.path.join(ROOT, rel), "w", encoding="utf-8", newline="") as handle:
        handle.write(text.replace("\n", ends[rel]))
print("written: %d pairs, %d carry lines moved, %d files" % (len(PAIRS), len(CARRY), len(docs)))
```

Expected last line: `written: 66 pairs, 17 carry lines moved, 9 files`. A file with mixed line ends would be levelled: `git diff --stat` shows it, and the builder stops.

## 2. The two blocks, added at the end of their pages

~~~page forge/project/PAGES.md
## other-vendor, How one use goes

.claude/skills/other-vendor/SKILL.md:
- Ground: one measurement, `measure/runs/20261226-cross-vendor-critic/README.md`; its Price holds the numbers of the skill's Budget.
- The program and the home are the command's arguments: the pinned program of the adapter's spec (`forge/specs/20261224-codex-exam-adapter-spec.md`, G2) and the signed-in exam home the README names (How the Codex critic was run).

## product-docs, A. The product is built and has no description

.claude/skills/product-docs/SKILL.md, its head and procedure A:
- The idea and its six success numbers: `forge/specs/20261226-product-docs-plan.md`. What worked, what failed and what it cost: `forge/specs/recon/20261227-docs-first-pass-notes.md`; read its Lessons before procedure A.
- The keys of the data file: `forge/specs/20261227-product-docs-tool-spec.md`.

## session-handoff, 1. Git, every repo the session touched

.claude/skills/session-handoff/SKILL.md:
- In the measured project "A comparison run leaves no traces in the project" (forge/project/COORDINATOR.md, Measuring runs), so it gets no commit.
~~~

~~~page forge/rule-origins.md
## .claude/skills/boot-diet/SKILL.md::The order of moves

carry: FS-7, FS-31
- "A breach never authorizes a" (case: B11)

## .claude/skills/boot-diet/SKILL.md::2. Relevance walk

carry: FS-27, FS-28, FS-42

## .claude/skills/boot-diet/SKILL.md::4. Trimmed and full pairs

carry: FS-22, FS-23
- "Confirm every path a trimmed" (case: B13)

## .claude/skills/boot-diet/SKILL.md::6. Report and commit

carry: FS-32

## .claude/skills/boot-diet/SKILL.md::How rules for agents are written

carry: FS-37, FS-38, FS-39, FS-45, FS-48
- "A retelling of a rule" (case: B13)

## .claude/skills/evidence/SKILL.md::evidence: rules for forks, repeated failures and spikes

- "Each rule is used at" (case: pull request 102; the record of where each rule came from: forge/specs/reports/20261214-adaptive-workflow-comparison.md)

## .claude/skills/idea-goal/SKILL.md::Hard rules

- "Facts are pinned, with their" (case: "CLAUDE.md hygiene pt. 6", a numbering that file no longer has)

## .claude/skills/other-vendor/SKILL.md::other-vendor: a planned review by a critic of another vendor

- "Asked by the owner" (case: L-687VTL)

## .claude/skills/other-vendor/SKILL.md::State

- "`forge/tools/other_vendor.py` launches the session and" (case: t-11115JHC, L-687VTL)

## .claude/skills/product-docs/SKILL.md::C. Upkeep: the page changes with the code

- "`changes` counts landings on main" (case: success number 4 of forge/specs/20261226-product-docs-plan.md)

## .claude/skills/product-docs/SKILL.md::D. The sweep after a change of the idea

- "Who. A scout proposes, a" (case: retro dadaf881)

## .claude/skills/session-handoff/SKILL.md::1. Git, every repo the session touched

carry: FS-138, FS-141

## .claude/skills/session-handoff/SKILL.md::2. Journal closed

carry: FS-143

## .claude/skills/session-handoff/SKILL.md::2a. Accepted work is in the committed HEAD

carry: FS-145, FS-146

## .claude/skills/session-handoff/SKILL.md::2b. Critic-trail candidates

carry: FS-149

## .claude/skills/session-handoff/SKILL.md::4. Size and the boot chain

- "Every file forge/BOOT.md and the" (case: B13)

## .claude/skills/session-handoff/SKILL.md::5. Background processes

carry: FS-158
- "A process tree of this" (case: docs/RUNBOOK.md 9.8 of the old forge)

## .claude/skills/session-handoff/SKILL.md::6. Retro

carry: FS-161

## .claude/skills/session-handoff/SKILL.md::7. Outcome and the last act

carry: FS-163, FS-164, FS-165

## .claude/skills/session-retro/SKILL.md::2. Reasons and answers

- "The ending only links. A" (case: L-106)

## .claude/skills/session-retro/SKILL.md::3. One file

carry: FS-188
- "One file per session, no" (case: P18)

## .claude/skills/session-retro/SKILL.md::4. Say it in chat

carry: FS-191, FS-193

## .claude/skills/session-retro/SKILL.md::5. Nothing is fixed from the entry

carry: FS-194, FS-195

## .claude/skills/session-retro/SKILL.md::6. Commit

carry: FS-196

## .claude/skills/session-retro/SKILL.md::Weekly reduction

carry: FS-204, FS-205, FS-206
~~~

## 3. The lines the commit owes

Into the commit message as they stand, one per line, no line of the builder's own. Each sentence below loses a number or many of its words with its pointer; no owner's word is needed for this kind.

~~~
rule-reworded: "the path liveness the refs job (B13) runs" -- "the path liveness the refs job runs"
rule-reworded: "the refs job, B13, checks that keys" -- "the refs job checks that keys and named paths resolve"
rule-reworded: "what PR 102 proposed as optional tools" -- "what one pull request proposed as optional tools"
rule-reworded: "where each came from and what was left out" -- "what was left out stays in the forge's own repository"
rule-reworded: "measured now, not remembered" -- "not remembered (CLAUDE.md, Worker duties)"
rule-reworded: "only what she alone" -- "only what the owner alone"
rule-reworded: "that stood in main (L-687VTL)" -- "a defect on a money path that stood in main"
rule-reworded: "One session through the exam's adapter" -- "One session through the project's adapter"
rule-reworded: "a run reproduced it: defect_found of 26.12.2026, L-687VTL" -- "a run reproduced it: defect_found of 26.12.2026)"
rule-reworded: "not commits (success number 4 of the plan)" -- "counts landings on main, not commits: a commit"
rule-reworded: "goes whole to one of them (retro dadaf881" -- "goes whole to one of them (302 places and three whole files"
rule-reworded: "In every repo this session touched (forge 2, its worktrees" -- "In every repo this session touched (this repository, its worktrees"
rule-reworded: "the refs job, B13, checks the backticked paths" -- "the refs job checks the backticked paths"
rule-reworded: "started detached (old forge docs/RUNBOOK.md 9.8)" -- "a deliberate long run is started detached"
rule-reworded: "One file per session, no money figures (P18)" -- "One file per session, no money figures"
~~~

Fifteen. What the tool prints beside them is in section 4 of the spec.
