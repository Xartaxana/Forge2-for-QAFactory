# N11, second file: the texts of the calibration page (L-705ZSB, t-11315ZSB)

Read with `forge/specs/20261228-forge-standalone-n11-calibration-spec.md`. The builder types nothing: the script of section 1 takes every line of main's page once, puts it into one of the blocks of section 2 and applies every pair. It writes only after every check has passed. Lines that move whole are named by their first words, never copied here.

## 1. The script

Copy the block into a scratch file `apply_n11.py`, then: `python -B apply_n11.py <worktree root> <path of this file>`.

```python
import json
import os
import re
import sys

ROOT, TEXTS = sys.argv[1], sys.argv[2]
G, O, M = "forge/calibration.md", "forge/rule-origins.md", "forge/project/mechanisms.json"
OWN = "forge/project/calibration-history.md"

# the class of every row, by its first cell: general, the project's (R1), dropped or not kept (R9)
KEPT = ("2 3 4 5 6 8 13 18 24 33 34 40 42 50 51 B1 B9 R1 R2 K1 K2 K3 K4 K5 K6 K8 K10 K11 K12 K13 K15 K17 PR1 "
        "K20 K21 K22 K24 K26").split()
OURS = "K16 K18 K19 K23 K25".split()
DROPPED = dict.fromkeys(("1 7 9 10 11 12 14 15 16 17 19 20 21 22 23 25 26 27 28 29 30 31 32 35 36 37 38 39 41 43 44 45 "
                         "46 47 48 49 52").split(), "dropped: ")
DROPPED.update({"K7": "covered by check 4", "K9": "covered by check 2", "K14": "not kept: no rule today"})

# rows whose case cell opens with "none yet in forge 2;"
NONE_YET = "2 3 4 5 6 8 34 R2 K1 K2 K3 K4 K5 K6 K8 K10 K11 K12 K13 K22".split()
# a pointer that ends the case cell: " (<pointer>) |" becomes " |"
TAILS = ["old check 2", "old check 3", "old check 4", "old check 5", "old check 6", "old check 8", "old check 18(e)",
         "old check 34", "theme H1", "theme H18", "theme H20", "theme H26", "theme H40", "old critic_snapshot.py",
         "old fix_round_count.py", "old calibration_counts.py", "old digest_form.py", "old canon_clock.py", "old wave.py", "L-76"]
# lines of the old forge's journal that open the caught case of a row
JOURNAL = [804, 893, 179, 4721, 1948, 5754]
TOOL, TOOL_DUE = "measure/tools/calibration.py", 13

PAIRS = [
    # row 3
    ("not falling between readings (L-460WAS) |", "not falling between readings |"),
    ("the builder count is the number L-460WAS tracks;", "the builder count is the number this row tracks;"),
    ("`none`/`?`: L-463WAS); baseline, window 08..15.12.2026 by this count, measured 2026-12-15T16:46:59Z UTC: 25 builder, "
     "26 designer, 16 other, of 67 (tool:", "`none`/`?`: a dispatch line with no role); the baseline is the project's (tool:"),
    # rows 4, 5, 8
    ('("reconciled at calibration", FR-1060) relies', '("reconciled at calibration") relies'),
    ("with window coverage, FR-1146) relies", "with window coverage) relies"),
    ("the `tier:` line; FR-1084) relies", "the `tier:` line) relies"),
    ("the detector is registered in this file or named externally",
     "the detector is registered in this file, on the project's page or named externally"),
    # rows 18, 33, 34
    ("| 18 | 18(a)-(d) dropped: machinery -- economic trend (recon C); 18(e) kept", "| 18 | 18(e) kept"),
    ('("read at calibration", FR-5) relies', '("read at calibration") relies'),
    ("against the baseline of old check 18(e), 17-23.11.2026 (one-call turns: coordinator 85 %, builder 77 %, critic 95 %, "
     "designer 66 %, scout 22 %); a role", "against the baseline; a role"),
    ("| 33 | 33(a)-(g) dropped: machinery -- piles and batches (recon C); 33(h) kept: old check 33(h), boot form (FG7-51), and "
     "`.claude", "| 33 | 33(h) kept: `.claude"),
    ("sample CLAUDE.md, forge/COORDINATOR.md and forge/BOOT.md for a rule",
     "sample CLAUDE.md, forge/COORDINATOR.md, forge/BOOT.md and the project's pages forge/project/COORDINATOR.md and "
     "forge/project/ROLES.md for a rule"),
    ("a target read at calibration, FR-38) relies", "a target read at calibration) relies"),
    ("the number goes to this file, not to a note, and no number in this file is itself visible",
     "the number goes to the Readings of the project's page, not to a note, and no number there is itself visible"),
    # B1, B9
    ("| B1 | forge/owner-words.yaml W-102 (", "| B1 | W-102 ("),
    ("| B9 | owner 25.11 ~21:22 (plan record 25.11.2026 21:22) |", "| B9 | the owner's word of 25.11.2026 |"),
    ("destroys by the table of forge/specs/20261226-retro-destructive.md section 1, is not",
     "discards what git cannot bring back (the docstring of `forge/tools/retro.py`; a table, where the project's page names "
     "one), is not"),
    ("in the `B9 classes` list under this table, so", "in the `B9 classes` list of the project's page, so"),
    # R1, R2
    ("never after each one) and the plan record 26.11 ~18:20 |", "never after each one) |"),
    ("weekly: `python -B measure/tools/seeded.py due` is read and noted",
     "weekly, where the project has an exam of its roles: its list of the roles due (the command: the project's page) is read "
     "and noted"),
    ("When she asks for one, the roles it prints as `due:` are run as participants of set `main` by Part B of "
     "`measure/seeded/EXAMS.md` (its steps 3 to 5 hold the commands, section 6 the rules of a run); an edit between exams is never "
     "blocked (tool: S11-7) |", "When the owner asks for one, the roles on that list are run by the rules the project's page names; "
     "an edit between exams is never blocked |"),
    ("(draft t-2037 Q6, no caught case)", "(no caught case)"),
    ("above 1.5x the old forge's baseline before", "above 1.5x the baseline before"),
    ("weekly: `python -B measure/tools/seeded.py live`; `worse`",
     "weekly, where the project has that exam: its live count (the command and the baseline: the project's page); `worse`"),
    ("`unmeasured:` lines are no verdict (tool: S11-7) |", "`unmeasured:` lines are no verdict |"),
    # K2, K6, K10, K15, K17
    ("prints the paths beyond the owns (L-95 item 3);", "prints the paths beyond the owns;"),
    ("`grep -vc reviewed:`; 11 of 141 on 02.12.2026); each", "`grep -vc reviewed:`); each"),
    ("`calibration: ...` (L-95 item 2) names", "`calibration: ...` names"),
    ("| K15 | walk t-9681 item 3, manual review pre-start check 1 |",
     "| K15 | a walk over the checks made before a manual review starts |"),
    ("(delivery by code, t-10313WAS)", "(delivery by code)"),
    ("is on another host, t-10314WAS, t-10316WAS)", "is on another host)"),
    # PR1
    ("first catcher: her moves of agents' priorities in the pane or by her word, read",
     "first catcher: the owner's moves of agents' priorities in the pane or by the owner's word, read"),
    ("whose note names her word or the pane", "whose note names the owner's word or the pane"),
    ("when she moved none:", "when the owner moved none:"),
    # K20, K22
    ("puts `Память: <ru> / <en> -- <found or ничего>` in the brief's facts",
     "puts the line `Память: ...`, in the form that print gives, in the brief's facts"),
    ("weekly reading: list the window's places:",
     "weekly reading, where the project's `other_vendor_adapter` is set: list the window's places:"),
    # K24
    ("| K24 | forge/specs/recon/20261226-product-docs-recon.md F2: nothing", "| K24 | nothing"),
    ("within three hours (forge/specs/recon/20261227-docs-first-pass-notes.md) |", "within three hours |"),
    ("weekly reading, numbers 3 to 5 of forge/specs/20261226-product-docs-plan.md: (a)",
     "weekly reading, where the project's `docs_data` is set, numbers 3 to 5: (a)"),
    ("the first reading takes `--since f3683ee4`, the merge that brought the `docs:` line into main;",
     "the first reading takes as `--since` the merge that brought the `docs:` line into main (its commit: the project's page; none "
     "named there: the commit that brought the forge into the project);"),
    ("read every page of forge/product-docs.json against", "read every page the project's `docs_data` names against"),
    ("(the first reading, 27.12.2026: 7 of 13", "(one first reading, 27.12.2026: 7 of 13"),
    ("in `measure/runs/<date>-docs-reading/README.md`;",
     "in `<date>-docs-reading/README.md` of the runs folder of the project's `measure_root` (none: under the Readings of the "
     "project's page);"),
    ("the refusing gate of the plan's phase 4 goes", "a refusing gate goes"),
    # K26
    ("with its cause (the five of section 1 of forge/specs/20261227-board-freshness-spec.md); more than two of ten is a finding; "
     "baseline 54 of 96 on 27.12.2026 |", "with its cause; more than two of ten is a finding; the baseline is the project's |"),
]
PAIRS += [("| %s | none yet in forge 2;" % i, "| %s | none yet;" % i) for i in NONE_YET]
PAIRS += [(" (%s) |" % t, " |") for t in TAILS]
PAIRS += [("C:/QAFactory/forge-repo/logs/journal/dev1.jsonl:%d (names: " % n, "a caught case of the old forge (") for n in JOURNAL]

# words of moved lines that are wrong or turn wrong by the move: K23 was row K22 when it was written; "this file" was the old page
OURS_PAIRS = [("a last reading with no K22 line is a finding", "a last reading with no K23 line is a finding"),
              ("(reading 3, this file)", "(reading 3, forge/calibration.md)")]
HEAD_PAIR = ("`forge/siblings.md`,", "`forge/siblings.md`, `forge/calibration.md`,")
# the project's mechanism rows that name a moved row: (old, new, places)
MECH = [("(calibration.md K16)", "(%s K16)" % OWN, 1), (G + " row for L-497LOQ", OWN + " row for L-497LOQ", 1),
        (G + " row K19", OWN + " row K19", 2), (G + " row K23", OWN + " row K23", 2),
        ("the last reading's (%s)" % G, "the last reading's (%s)" % OWN, 1)]
LEFT = re.compile(r"forge 2|measure/|[Ff]actory|\bL-\d|\bt-\d|old check|theme H|dev1|\b[Ss]he\b|\b[Hh]er\b")

docs, ends = {}, {}


def stop(why):
    sys.exit("stop, nothing written: " + why)


def get(rel):
    if rel not in docs:
        path = os.path.join(ROOT, rel)
        if not os.path.isfile(path):
            stop("%s is absent" % rel)
        with open(path, encoding="utf-8", newline="") as handle:
            raw = handle.read()
        ends[rel] = "\r\n" if "\r\n" in raw else "\n"
        docs[rel] = raw.replace("\r\n", "\n")
    return docs[rel]


def swap(text, old, new, where, due=1):
    if text.count(old) != due:
        stop("%s: %d times, %d expected: %r" % (where, text.count(old), due, old))
    return text.replace(old, new)


fence = "~" * 3
with open(TEXTS, encoding="utf-8") as handle:
    parts = handle.read().split("\n" + fence + "page ")[1:]
blocks = {part.split("\n", 1)[0]: part.split("\n", 1)[1].split("\n" + fence)[0] + "\n" for part in parts}
if sorted(blocks) != sorted((G, OWN, O)):
    stop("page blocks: %s" % sorted(blocks))
if os.path.lexists(os.path.join(ROOT, OWN)):
    stop("%s exists already" % OWN)
if not os.path.isfile(os.path.join(ROOT, M)):
    stop("%s is absent: N8 has not landed" % M)

# every line of main's page is a row with a class, or one of the other lines the blocks name
rows, rest = {}, []
for line in get(G).split("\n"):
    cell = re.match(r"\| (\S+) \| ", line)
    if not cell or cell.group(1) == "check":
        rest.append(line)
    elif cell.group(1) in rows:
        stop("two rows %s" % cell.group(1))
    else:
        rows[cell.group(1)] = line
known = set(KEPT) | set(OURS) | set(DROPPED)
if set(rows) != known:
    stop("rows with no class, to the Lead: %s; rows gone: %s" % (sorted(set(rows) - known), sorted(known - set(rows))))
for key, start in DROPPED.items():
    if not rows[key].startswith("| %s | %s" % (key, start)):
        stop("row %s does not start with %r any more: its class goes to the Lead" % (key, start))
classes, used = [line for line in rest if line.startswith("- ")], set()


def one(start):
    found = [line for line in rest if line.startswith(start)]
    if len(found) != 1:
        stop("%s: %d lines start with %r, one expected" % (G, len(found), start))
    used.add(found[0])
    return found[0]


def expand(block):
    out = []
    for line in block.split("\n"):
        if line == "@@rows kept":
            out += [rows.pop(key) for key in list(rows) if key in KEPT]
        elif line == "@@rows dropped":
            out += [rows.pop(key) for key in list(rows) if key in DROPPED]
        elif line == "@@classes":
            out += classes
        elif line.startswith("@@row "):
            out.append(rows.pop(line[6:]))
        elif line.startswith("@@line "):
            out.append(one(line[7:]))
        else:
            out.append(line)
    return "\n".join(out)


before = len(get(G).encode("utf-8"))
page, history, origins = expand(blocks[G]), expand(blocks[OWN]), expand(blocks[O])
lost = [line[:60] for line in rest if line.strip() and line not in used and line not in classes]
if rows or lost:
    stop("lines no block takes: %s %s" % (sorted(rows), lost))
for old, new in PAIRS:
    page = swap(page, old, new, G)
page = swap(page, TOOL, "<calibration_tool>", G, TOOL_DUE)
if LEFT.search(page):
    stop("%s still names: %s" % (G, sorted(set(LEFT.findall(page)))))

for old, new in OURS_PAIRS:
    history = swap(history, old, new, OWN)

mech = get(M)
for old, new, due in MECH:
    mech = swap(mech, old, new, M, due)
json.loads(mech)
docs[O] = swap(get(O), *HEAD_PAIR, O).rstrip("\n") + "\n\n" + origins
docs[M], docs[G], docs[OWN] = mech, page, history
print("bytes: %s %d -> %d, %s %d" % (G, before, len(page.encode("utf-8")), OWN, len(history.encode("utf-8"))))
for rel, text in docs.items():
    with open(os.path.join(ROOT, rel), "w", encoding="utf-8", newline="") as handle:
        handle.write(text.replace("\n", ends.get(rel, "\n")))
print("written: %d pairs, %d rows kept, %d moved, %d class lines, %d files"
      % (len(PAIRS) + len(OURS_PAIRS), len(KEPT), len(OURS) + len(DROPPED), len(classes), len(docs)))
```

A line `@@...` in a block of section 2 is an order to the script: `@@line <first words>` takes main's one line that starts so, `@@row <id>` one row, `@@rows kept` and `@@rows dropped` the rows of that class in main's order, `@@classes` the class lines of row B9, however many main holds. No such line reaches a page.

## 2. The three blocks

~~~page forge/calibration.md
@@line # Calibration carry list

One row per check of the weekly calibration. A number that is missing here is a check of one project alone, on the project's page, or one dropped or read in another row. The Architect reads the page weekly and closes the reading with a `calibrated` line in the journal; `<last reading>` is the time of the last one, before the first reading the day the forge came into the project. A row is kept by a caught case or, while it says `none yet`, by the rule that relies on the check. Where a row names a first catcher, the weekly reading is the detector behind it.

`<calibration_tool>` stands for the value of that key in `forge/project/project.json`; where it is `null`, the Architect counts by hand from what the row reads: the journal, the git log, the transcripts, the work list. What only the project has stands on its page, forge/project/calibration-history.md, where it exists: its own checks, read together with this table, its commands and baselines for these rows, the class lines of row B9 and the readings. With no baseline there, the first reading sets it. A new check that exists only for the product goes to that page.

@@line | check |
@@line |---
@@rows kept

`B9 classes` and the Readings: the project's page. Whoever does the reading writes both there, in the commit of that reading; where the page is absent, the first reading makes it, with the headings `Classes of entries (row B9)` and `Readings`.
~~~

~~~page forge/project/calibration-history.md
# The project's calibration: its own checks, readings and history

Read with forge/calibration.md at every weekly reading, down to the readings; the last section is history. Each reading adds a line of its own under Readings (`4 on <date> (window ...): ...`), and brings the classes and their `read through` date up to it.

## The project's own checks

| check | caught case (path:line) | outcome protected | how it runs now |
|---|---|---|---|
@@row K16
@@row K18
@@row K19
@@row K23
@@row K25

## What the project adds to the general rows

| check | what stands here |
|---|---|
| 3 | baseline, window 08..15.12.2026 by this count, measured 2026-12-15T16:46:59Z UTC: 25 builder, 26 designer, 16 other, of 67 |
| 18 | the baseline of old check 18(e), 17-23.11.2026 (one-call turns: coordinator 85 %, builder 77 %, critic 95 %, designer 66 %, scout 22 %) |
| B9 | which commands destroy: the table of `forge/specs/20261226-retro-destructive.md`, section 1 |
| R1 | the list of the roles due: `python -B measure/tools/seeded.py due`. When the owner asks for one, the roles it prints as `due:` are run as participants of set `main` by Part B of `measure/seeded/EXAMS.md` (its steps 3 to 5 hold the commands, section 6 the rules of a run) |
| R2 | the live count: `python -B measure/tools/seeded.py live`; its baseline is the old forge's |
| K6 | 11 of 141 on 02.12.2026 |
| K24 | the first reading takes `--since f3683ee4`, the merge that brought the `docs:` line into main |
| K26 | each untrue one is named with its cause (the five of section 1 of `forge/specs/20261227-board-freshness-spec.md`); baseline 54 of 96 on 27.12.2026 |

## Classes of entries (row B9)

@@line B9 classes (
@@classes

## Readings

@@line Readings: 1 on

## Checks dropped, not kept, or read in another row

@@line One row per old weekly calibration check

@@line Rows K1 to K14

| check | why | outcome protected | how it runs now |
|---|---|---|---|
@@rows dropped
| 18(a)-(d) | dropped: machinery -- economic trend (recon C) | - | - |
| 33(a)-(g) | dropped: machinery -- piles and batches (recon C) | - | - |
~~~

~~~page forge/rule-origins.md
## forge/calibration.md::Calibration carry list

@@line carry:
- "2" (case: old check 2)
- "3" (case: old check 3; L-460WAS, L-463WAS)
- "4" (case: old check 4; FR-1060)
- "5" (case: old check 5; FR-1146)
- "6" (case: old check 6)
- "8" (case: old check 8; FR-1084)
- "13" (case: dev1.jsonl:804)
- "18" (case: old check 18(e); FR-5)
- "24" (case: dev1.jsonl:893)
- "33" (case: old check 33(h); FG7-51)
- "34" (case: old check 34; FR-38)
- "40" (case: dev1.jsonl:179)
- "42" (case: dev1.jsonl:4721)
- "50" (case: dev1.jsonl:1948)
- "51" (case: dev1.jsonl:5754)
- "B9" (case: plan record 25.11.2026 21:22)
- "R1" (case: plan record 26.11 ~18:20; S11-7)
- "R2" (case: draft t-2037 Q6; S11-7)
- "K1" (case: theme H1)
- "K2" (case: theme H18; L-95 item 3)
- "K3" (case: theme H20)
- "K4" (case: theme H26)
- "K5" (case: theme H40)
- "K6" (case: old critic_snapshot.py)
- "K8" (case: old fix_round_count.py)
- "K10" (case: old calibration_counts.py; L-95 item 2)
- "K11" (case: old digest_form.py)
- "K12" (case: old canon_clock.py)
- "K13" (case: old wave.py)
- "K15" (case: walk t-9681 item 3, manual review pre-start check 1)
- "K17" (case: t-10313WAS, t-10314WAS, t-10316WAS)
- "K21" (case: L-76)
- "K24" (case: forge/specs/recon/20261226-product-docs-recon.md F2; forge/specs/recon/20261227-docs-first-pass-notes.md; its numbers and its phase 4: forge/specs/20261226-product-docs-plan.md)
~~~

## 3. The lines the commit owes

Into the commit message as they stand, one per line, no line of the builder's own. Each sentence below loses a number with its pointer; no owner's word is needed for this kind.

~~~
rule-reworded: "none yet in forge 2" -- "| 3 | none yet"
rule-reworded: "readings (L-460WAS)" -- "not falling between readings | weekly reading"
rule-reworded: "the number L-460WAS tracks" -- "the number this row tracks"
rule-reworded: "none/?: L-463WAS" -- "none/?: a dispatch line with no role"
rule-reworded: "FR-1060) relies on it" -- "relies on it | a role's self-declared model"
rule-reworded: "FR-1146) relies on it" -- "relies on it | Lead-tier work done by a model"
rule-reworded: "(old check 6) | an accept written" -- "relies on it | an accept written by"
rule-reworded: "FR-1084) relies on it" -- "relies on it | a mechanism added with no named detector"
rule-reworded: "against the baseline of old check 18(e)" -- "the one-call turn before them, against the baseline"
rule-reworded: "old check 33(h), boot form" -- "33(h) kept: .claude/skills/boot-diet/SKILL.md relies on it"
rule-reworded: "calibration, FR-38) relies on it" -- "relies on it | a brief that grows prose"
rule-reworded: "C:/QAFactory/forge-repo/logs/journal/dev1.jsonl" -- "a caught case of the old forge"
rule-reworded: "plan record 25.11.2026 21:22" -- "the owner's word of 25.11.2026"
rule-reworded: "destroys by the table of" -- "discards what git cannot bring back"
rule-reworded: "and the plan record 26.11" -- "never after each one) | a reworded role file"
rule-reworded: "prediction (draft t-2037 Q6" -- "origin: prediction (no caught case)"
rule-reworded: "on it (theme" -- "never retried) relies on it | a flaky test"
rule-reworded: "(L-95 item 2) names a calibration" -- "names a calibration overdue"
rule-reworded: "walk t-9681 item 3" -- "a walk over the checks made"
rule-reworded: "delivery by code, t-10313WAS" -- "non-tooling reject (delivery by code)"
rule-reworded: "on another host, t-10314WAS" -- "when the transcript is on another host)"
rule-reworded: "23.12.2026 (L-76)" -- "the owner's word of 23.12.2026 | the transcript archive"
rule-reworded: "product-docs-recon.md F2" -- "| K24 | nothing compared a text"
rule-reworded: "numbers 3 to 5 of forge/specs/20261226-product-docs-plan.md" -- "docs_data is set, numbers 3 to 5"
rule-reworded: "docs-first-pass-notes.md" -- "within three hours | a product's description"
rule-reworded: "a last reading with no K22 line" -- "a last reading with no K23 line"
~~~

Twenty-six. The first covers 17 rows, the twelfth six, "on it (theme" four. What the tool prints beside them is in section 4 of the spec.
