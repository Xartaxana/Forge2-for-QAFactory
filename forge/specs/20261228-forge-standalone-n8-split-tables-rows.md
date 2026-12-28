# N8, second file: the scripts, the whole halves and the new words (L-705ZSB, t-11283ZSB)

Part of `forge/specs/20261228-forge-standalone-n8-split-tables-spec.md`; section numbers with "spec" mean that file. The three scripts are one-off: the builder saves them in his scratch folder, runs them from the root of his worktree and does not commit them. None was run by the designer (`estimate, not verified`).

## A. `split_n8.py`: the side of each row of the three long tables

```python
"""One-off of node N8. From the repository root: split_n8.py          prints the counts
                                                 split_n8.py --write  writes both halves; a second run moves only new rows"""
import json
import os
import re
import sys

sys.path.insert(0, "forge/tools")
import project
import ties

MECH, JOBS, REFS = "forge/mechanisms.json", "forge/ci-jobs.json", "forge/refs.json"
DATA = project.read(".", ("project_files", "counted_rows", "names"))
NAMES = [ties.pattern_of(name) for name in DATA["names"]]
PREFIXES = {row["prefix"] for row in DATA["counted_rows"]}
# spec 2.1: places that the starter or a general tool's own code names in every project
PLACES = ["forge/project/**", "forge/BOOT.md", "forge/worklist.yaml", "forge/worklist-rows.yaml", "forge/owner-words.yaml",
          "forge/baselines/**", "forge/specs/**", "forge/archive/**", "logs/**", "forge/rule-origins.md", "forge/remote.json"]
KEY = re.compile(r"card line|plan \S+|(?:[A-Z]|[LWDP]-|t-)\d\S*")  # a token that is a key of this project's records


def twin(rel):
    return "forge/project/" + rel.rsplit("/", 1)[-1]


def load(rel, empty):
    if not os.path.exists(rel):
        return empty
    with open(rel, encoding="utf-8") as handle:
        return json.load(handle)


def own(path):
    return project.covers(DATA["project_files"], path) and not project.covers(PLACES, path)


def named(text):
    return any(pattern.search(text) for pattern in NAMES)


def job_side(row):
    text = " ".join([row["command"]] + list(row.get("feed", {}).values()))
    return " --home" in text or any(own(path) for path in re.findall(r"[\w.-]+(?:/[\w.*-]+)+", text))


def mech_side(row, jobs):
    head, colon, rest = row["id"].partition(":")
    if not colon:
        return own(row["id"])
    if head == "ci" and rest in jobs:
        return jobs[rest]
    if head == "settings" or head in PREFIXES:
        return head != "settings"
    sys.exit("undecided: mechanism row %s: hand it to the Lead" % row["id"])


def refs_side(part, row):
    if part in ("line_ref_aliases", "local_roots"):
        return True
    if part in ("allow", "legacy"):
        token = row.get("token", "")
        return project.covers(DATA["project_files"], row["file"]) or bool(KEY.fullmatch(token)) or named(token)
    value = row if isinstance(row, str) else row["glob"]
    return own(value) or named(value)


def cut(where, rows, mine, side):
    """(general rows, the project's: those that stood in the twin, then the moved ones)."""
    moved = [row for row in rows if side(row)]
    kept = [row for row in rows if not side(row)]
    print("%-32s general %3d, project %3d" % (where, len(kept), len(mine) + len(moved)))
    return kept, mine + moved


def one_per_line(rows, indent=""):
    return ",\n".join(indent + json.dumps(row, ensure_ascii=False) for row in rows)


def mech_text(rows):
    return '{"rows": [\n%s\n]}\n' % one_per_line(rows)


def jobs_text(rows):
    return "[\n%s\n]\n" % one_per_line(rows, "  ")


def refs_text(doc):
    return json.dumps(doc, indent=1, ensure_ascii=False) + "\n"


def main():
    jobs, my_jobs = load(JOBS, None), load(twin(JOBS), [])
    side_of = {row["id"]: job_side(row) for row in jobs}
    side_of.update({row["id"]: True for row in my_jobs})
    out = {}
    halves = cut(JOBS, jobs, my_jobs, job_side)
    out[JOBS], out[twin(JOBS)] = map(jobs_text, halves)
    halves = cut(MECH, load(MECH, None)["rows"], load(twin(MECH), {"rows": []})["rows"], lambda row: mech_side(row, side_of))
    out[MECH], out[twin(MECH)] = map(mech_text, halves)
    refs, mine = load(REFS, None), load(twin(REFS), {})
    for part in project.TABLES[REFS]:
        refs[part], moved = cut("refs.json " + part, refs[part], mine.get(part, []), lambda row: refs_side(part, row))
        if moved:
            mine[part] = moved
    out[REFS], out[twin(REFS)] = refs_text(refs), refs_text(mine)
    if "--write" in sys.argv:
        for rel, text in out.items():
            with open(rel, "w", encoding="utf-8", newline="\n") as handle:
                handle.write(text)


main()
```

`refs[part]` keeps its key even when its list becomes `[]`: `project.rows` refuses a twin's list that the general half lacks.

Expected on the tables of today with N2's token `{tests}` in the row `tests` (without it that row and its `ci:tests` read as the project's; counted by hand from the facts file; the builder's own numbers are larger by the rows of N2 to N7, and each difference must be such a row):

| Table | general | project |
| --- | --- | --- |
| `ci-jobs.json` | 16 | 21 |
| `mechanisms.json`, with the row of node N6 | 81 | 81 |
| `refs.json` `scan` | 7 | 0 |
| `refs.json` `code_kinds` | 10 | 0 |
| `refs.json` `line_ref_aliases` | 0 | 2 |
| `refs.json` `line_ok` | 1 | 1 |
| `refs.json` `allow` | 5 | 71 |
| `refs.json` `legacy` | 0 | 10 |
| `refs.json` `local_roots` | 0 | 1 |
| `refs.json` `path_scan` | 6 | 0 |
| `refs.json` `path_suffixes` | 10 | 0 |

## B. The three short tables, whole, after commit 2 (the pure move)

Only N8 writes `budgets.json` and `carriers.json`, and `rule-cuts.json` has no other writer after N1, so whole files are safe. If one of them differs from the text the facts file counted, the builder stops and says so.

`forge/budgets.json`:

```json
{
  "schema": "budgets/1",
  "rows": {
    "rules_worker": {"unit": "bytes", "paths": ["CLAUDE.md", ".claude/agents/*.md"], "ceiling": 50000},
    "rules_coordinator": {"unit": "bytes", "paths": ["forge/COORDINATOR.md", "forge/BOOT.md"], "ceiling": 63187},
    "boot_page": {"unit": "bytes", "paths": ["forge/BOOT.md"], "ceiling": 6104},
    "forge_code": {"unit": "nonblank_lines", "paths": ["forge/tools/**/*.py", "forge/hooks/**/*.py", "forge/board/**/*.py", "measure/tools/**/*.py"], "ceiling": null},
    "plan_spec": {"unit": "bytes", "paths": ["forge/specs/*.md"], "ceiling": null},
    "agents_md": {"unit": "bytes", "paths": ["AGENTS.md"], "ceiling": 1024},
    "mechanisms": {"unit": "mechanisms", "ceiling": null},
    "layer3_kept": {"unit": "kept", "paths": ["forge/TESTING.md"], "ceiling": 0},
    "stage_start_load": null,
    "crap_limit": {"unit": "limit", "ceiling": 20}
  }
}
```

`forge/project/budgets.json`:

```json
{
  "rows": {
    "factory_code": {"unit": "nonblank_lines", "paths": ["factory/tools/**/*.go", "factory/hooks/**/*.go", "factory/cmd/**/*.go"], "ceiling": null},
    "gate_rules": {"unit": "rows", "paths": ["factory/data/gate-rules.yaml"], "ceiling": 50},
    "go_cyclomatic": {"unit": "limit", "ceiling": 15},
    "go_cognitive": {"unit": "limit", "ceiling": 15},
    "go_coverage": {"unit": "limit", "floor": 85}
  }
}
```

`forge/rule-cuts.json`:

```json
{
  "schema": "rule-cuts/1",
  "files": ["CLAUDE.md", "forge/COORDINATOR.md", "forge/BOOT.md", ".claude/agents/*.md", ".claude/skills/*/SKILL.md",
            "forge/PRINCIPLES.md", "forge/TESTING.md", "forge/calibration.md", "forge/siblings.md",
            "forge/rule-origins.md", "forge/project/*.md"],
  "keep": 0.6,
  "prefix": 4,
  "gist_min": 3,
  "not_confirming": []
}
```

`forge/project/rule-cuts.json`:

```json
{
  "files": ["factory/RULES.md"],
  "not_confirming": ["W-188"]
}
```

`forge/carriers.json`: the file of today without its last row (and without the comma before it). `forge/project/carriers.json`:

```json
[
  {"carrier": "measure/runs/** with the command that produced them", "what goes there": "measured numbers"}
]
```

## C. `same_n8.py <commit>`: the joined tables against a commit

```python
"""One-off of node N8. same_n8.py <commit>: each joined table of the tree against the same table at the commit. Exit 0 equal."""
import json
import sys

sys.path.insert(0, "forge/tools")
import ci
import project

BASE, red = sys.argv[1], 0
STRICT = {("forge/refs.json", "code_kinds"), ("forge/rule-cuts.json", "files"), ("forge/rule-cuts.json", "not_confirming"),
          ("forge/carriers.json", None)}  # here the order is part of the meaning or of a comparison


def rows_of(value):
    pairs = value.items() if isinstance(value, dict) else enumerate(value)
    return sorted(json.dumps([key if isinstance(value, dict) else "", row], sort_keys=True, ensure_ascii=False) for key, row in pairs)


for rel, parts in project.TABLES.items():
    old, new = project.rows(".", rel, BASE), project.rows(".", rel)
    if None not in parts and {k: v for k, v in old.items() if k not in parts} != {k: v for k, v in new.items() if k not in parts}:
        print("DIFFERS %s: its scalars" % rel)
        red = 1
    for part in parts:
        a, b = (old, new) if part is None else (old[part], new[part])
        gone, come = [r for r in rows_of(a) if r not in rows_of(b)], [r for r in rows_of(b) if r not in rows_of(a)]
        order = list(a) == list(b)
        bad = bool(gone or come or len(a) != len(b) or ((rel, part) in STRICT and not order))
        red |= bad
        print("%s %s %s: %d rows, order %s" % ("DIFFERS" if bad else "equal", rel, part or "", len(b), "kept" if order else "changed"))
        for row in gone + come:
            print("   ", "-" if row in gone else "+", row[:160])


def entries(rev):
    return sorted(ci.entries(ci.jobs(".", rev)), key=lambda entry: entry["id"])


same = entries(BASE) == entries(None)
print("equal ci matrix" if same else "DIFFERS ci matrix")
sys.exit(1 if red or not same else 0)
```

After commit 2 it must exit 0. After commits 3 and 4 it exits 1, and its `-` and `+` lines are exactly the rows of D, E and F.

## D. `reword_n8.py`: the new words of the general rows

The list is the "changed row, old words, new words" table of the brief: (row, field, old words, new words). After the split 20 of the 53 rows of general files that name the project are still in the general half; the other 33 rows are the project's and keep their words, but for the path of the job list, which becomes the twin's. Five more rows state a count that a split table makes false.

```python
"""One-off of node N8, after split_n8.py --write. Prints a pair whose old words are gone, and every name still left; exit 1 on one."""
import json
import re
import sys

sys.path.insert(0, "forge/tools")
import project
import ties

RUN = "measure/runs/20261226-writers-protocol/"
WORDS = [
    ("ci:clone", "protects", "in forge or factory code", "in the judged code"),
    ("ci:lint", "protects", "in the forge or factory roots", "in the judged roots"),
    ("ci:tests", "protects", "the test files under forge/tests and measure/tests run", "the test files of the folders with the word `tests` run"),
    ("ci:tests", "cost", "pytest forge/tests measure/tests -q", "pytest {tests} -q"),
    ("ci:words", "protects", "resolves in forge 2,", "resolves in the tree,"),
    ("ci:suppress", "detector", "forge/tests/test_quality_ratchets.py::test_suppress_stale_and_factory_requires_word and ::test_repeated_suppression_is_new",
     "the suppression rows of forge/tests/test_quality_ratchets.py, ::test_repeated_suppression_is_new among them"),
    ("ci:tlc", "origin", "on the real tools: " + RUN + "README.md", "on the real tools (record L-677NVY)"),
    ("ci:tlc", "cost", "in the cloud session (" + RUN + "build/mech-A.txt)", "in the cloud session (record L-677NVY)"),
    ("ci:tlc", "cost", "run 52029988972 (" + RUN + "build/actions-tlc-52029988972.txt)", "run 52029988972"),
    ("forge/tools/tlc.py", "cost", "on 4 cores (" + RUN + "build/mech-A.txt)", "on 4 cores (record L-677NVY)"),
    ("forge/tools/replay.py", "cost", "in the cloud session (" + RUN + "build/mech-B5.txt)", "in the cloud session (record L-677NVY)"),
    ("forge/tools/other_vendor.py", "origin", "the measurement measure/runs/20261226-cross-vendor-critic/README.md", "its measurement of 26.12.2026"),
    ("forge/tools/landing.py", "origin", "(measure/runs/20261224-ours-merge-reverts: 27 files", "(measured 24.12.2026: 27 files"),
    ("forge/tools/memory.py", "origin", "measures measure/runs/20261222-memory-recall and 20261223-memory-recall-hard",
     "two measurements of recall, 22.12.2026 and 23.12.2026"),
    ("forge/hooks/git/pre-commit", "origin", "(forge 2 public from its first push;", "(the forge public from its first push;"),
    ("forge/hooks/git/pre-push", "protects", "measure clearance", "clearance of measuring runs"),
    ("forge/remote.json", "protects", "measure clearance", "clearance of measuring runs"),
    ("forge/hooks/secret_scan.py", "protects", "reads only factory/data/secret-patterns.yaml", "reads only the table the key `secret_patterns` names"),
    ("forge/hooks/session_start.py", "protects", "the old factory repositories", "the repositories of the key `other_repos`"),
    ("forge/hooks/session_start.py", "origin", "names FH-1007 and FH-4151 (the old forge printed the rule files at every start) as its case",
     "names as its case that the old forge printed the rule files at every start"),
    ("forge/tools/dispatch.py", "protects", "a builder's on factory/,", "a builder's on the product's folder,"),
    ("forge/tools/dispatch.py", "origin", "card B18 (d) and FH-6044 (a wrong path)", "card B18 (d) and a wrong path in the old forge"),
    ("forge/tools/trail.py", "origin", "dev1.jsonl:252 and :274;", "two dispatches in the journal of the old forge;"),
    ("forge/tools/lint_ratchet.py", "protects", "and forge/tests, measure/tests only shrink", "and the folders of tests only shrink"),
    ("forge/tools/words.py", "protects", "inside forge 2", "inside the forge"),
    ("forge/tools/words.py", "pays", "inside forge 2", "inside the forge"),
    ("forge/ci-jobs.json", "cost", "one row per job (34 today: 34 built, 0 not_built), optional", "one row per job, optional"),
    ("forge/carriers.json", "pays", "the Lead reads six rows", "the Lead reads each row"),
    ("forge/refs.json", "cost", "420 nonblank lines of data", "under 200 nonblank lines of data"),
    ("forge/carriers.json", "cost", "8 lines of data; read once", "one line of data per row; read once"),
    ("forge/budgets.json", "cost", "17 nonblank lines of data", "one line of data per ceiling"),
    ("forge/rule-cuts.json", "cost", "9 lines of data; read by rule_cuts", "a few lines of data; read by rule_cuts"),
]
MECH, REFS = "forge/mechanisms.json", "forge/refs.json"

with open(MECH, encoding="utf-8") as handle:
    rows = {row["id"]: row for row in json.load(handle)["rows"]}
for key, field, old, new in WORDS:
    if old in rows.get(key, {}).get(field, ""):
        rows[key][field] = rows[key][field].replace(old, new)
    else:
        print("not there, changed by an earlier node: %s %s: %s" % (key, field, old))
with open(MECH, "w", encoding="utf-8", newline="\n") as handle:
    handle.write('{"rows": [\n%s\n]}\n' % ",\n".join(json.dumps(row, ensure_ascii=False) for row in rows.values()))
with open(REFS, encoding="utf-8") as handle:
    text = handle.read()
with open(REFS, "w", encoding="utf-8", newline="\n") as handle:
    handle.write(text.replace('"worker rules, written in forge 2"', '"worker rules"'))

TWIN = "forge/project/mechanisms.json"
with open(TWIN, encoding="utf-8") as handle:
    text = handle.read()
with open(TWIN, "w", encoding="utf-8", newline="\n") as handle:
    handle.write(text.replace("forge/ci-jobs.json", "forge/project/ci-jobs.json"))  # every job a row here names has moved

left = 0
names = [(name["id"], ties.pattern_of(name)) for name in project.read(".", ("names",))["names"]]
for table in project.TABLES:
    with open(table, encoding="utf-8") as handle:
        for number, line in enumerate(handle, 1):
            for name, pattern in names:
                for hit in pattern.finditer(line):
                    left = 1
                    print("still named: %s:%d: %s: %s" % (table, number, name, re.sub(r"\s+", " ", line[max(0, hit.start() - 40):hit.end() + 40])))
sys.exit(left)
```

How the builder reads its output:
- `not there`: allowed only for rows of `ci:tests`, `lint_ratchet.py` (N2), `secret_scan.py`, `session_start.py`, `pre-push`, `remote.json` (N4). For any other row it is a finding: he stops and returns it.
- `still named`: expected once, for `forge/budgets.json` (`forge_code`), until E is written. Any other line is a row this list does not know: it goes to the Lead with the line as printed. The builder writes no new words of his own.

The paths of measuring runs leave the rows, not the record: L-677NVY, L-97, L-513LOQ and L-681YTF each hold the folder's name in `forge/worklist.yaml` (Grep, 28.12.2026), and each stands in the same row.

## E. Rows added or changed by hand in commit 3

`forge/budgets.json`, the row `forge_code` becomes:

```json
    "forge_code": {"unit": "nonblank_lines", "uses": "forge-lines", "ceiling": null},
```

`forge/mechanisms.json`, six rows after the row `forge/project/project.json`:

```json
{"id": "forge/project/mechanisms.json", "protects": "the project's own mechanism rows stand apart from the forge's, so a new release of the forge does not touch them.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "one more file read wherever forge/mechanisms.json is read.", "pays": "the role that adds a mechanism and picks the half.", "detector": "`size_ratchet.py` is red when an answered row of the base is gone (CI row `size`); a general file's row in this half reds forge/tests/test_home.py.", "skip": "`project.rows` joins both halves for every reader; an unreadable half is exit 2."},
{"id": "forge/project/ci-jobs.json", "protects": "the project's own CI rows stand apart from the forge's; a row here may be fed by a general row, never the reverse.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "one more file read per run of ci.py.", "pays": "the role that adds a job and picks the half.", "detector": "`ci.py check` is red when a built row of the base is gone.", "skip": "`ci.jobs` joins both halves for the run and the workflow; an unreadable half is exit 2."},
{"id": "forge/project/budgets.json", "protects": "the ceilings of the project's own code and data stand apart from the forge's.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "one more file read per run of a tool that reads a ceiling.", "pays": "the role that raises a ceiling and records it.", "detector": "`size_ratchet.py` is red on a row of the base that is gone or raised with no `ratchet-raise:` line.", "skip": "`project.rows` joins both halves for every reader; an unreadable half is exit 2."},
{"id": "forge/project/refs.json", "protects": "the exceptions of the reference check that rest on this project's files and records stand apart, so the forge's list is not stale in another project.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "one more file read per run of refs.py.", "pays": "the author who adds an `allow` row and picks the half.", "detector": "a lost row turns the finding it covered red in the CI row `refs`; a row that covers nothing is `stale` there.", "skip": "`project.rows` joins both halves; an unreadable half is exit 2."},
{"id": "forge/project/rule-cuts.json", "protects": "the project's own rule files are watched by the cut gate, and the words that never confirm a cut here are listed.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "one more file read per run of rule_cuts.py and carry.py.", "pays": "the role that adds a rule file of the project.", "detector": "`rule_cuts.py` is red on a changed list `files` with no `ratchet-raise:` line (CI row `rule-cuts`).", "skip": "`project.rows` joins both halves; an unreadable half is exit 2."},
{"id": "forge/project/carriers.json", "protects": "the end-of-session checklist also names the places this project alone keeps.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "one more file read per session start and per snapshot.", "pays": "the Lead, who reads each row.", "detector": "forge/tests/test_home.py::test_each_half_holds_its_own_rows goes red when the project's row is gone.", "skip": "`snapshot.py` joins both halves; an unreadable half prints `malformed` and names the file."},
```

## F. Rows changed in commit 4

`forge/budgets.json`:

```json
    "rules_worker": {"unit": "bytes", "paths": ["CLAUDE.md", ".claude/agents/*.md", "forge/project/ROLES.md"], "ceiling": 50000},
    "rules_coordinator": {"unit": "bytes", "paths": ["forge/COORDINATOR.md", "forge/BOOT.md", "forge/project/COORDINATOR.md"], "ceiling": 63187},
```

`forge/refs.json`, list `scan`, last row:

```json
  {
   "glob": "forge/project/*.md",
   "reason": "the project's own rule pages"
  }
```

`forge/refs.json`, list `path_scan`, two last entries: `"forge/project/COORDINATOR.md"`, `"forge/project/ROLES.md"`.
