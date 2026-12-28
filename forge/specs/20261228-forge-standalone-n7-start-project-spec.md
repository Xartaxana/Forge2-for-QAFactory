# Node N7: starting a project, and the journal's first number (L-705ZSB, t-11276ZSB)

designer: this file; fix round by the Lead, 28.12.2026, after the plan review `reviews/20261228-forge-standalone-n7-start-project-review.md` (F1-F8)
Frame: `forge/specs/20261227-forge-standalone-phase1-frame-spec.md` (part 1) and `...-spec-part2.md` (part 2). It decides; this draft settles the texts of the starters and the outcomes the row N7 leaves open.
Память: новый проект начинается одной командой; пустые хранилища; первая карточка / start a new project; create empty stores; first task id seed -- W-885ZSB (one area named by the product); else nothing (a miss is no proof)

**[unrun]** marks a claim about a command's outcome that was read from code and not run (the designer has no shell). The builder runs each and reports the difference. The plan critic ran all of them but rows 5 and 9 on a prototype, with the outcomes as written; row 2 only in its present form.

## 1. Scope, invariants, checks

`forge/tools/start_project.py` is new: one run writes the project's data file, its pages and its empty stores. `journal.py` stops naming this project, takes the first number of a new project from the key `first_task`, and reads `forge/forge-words.yaml` only at home.

Frame invariants touched: I2 (nothing changes here), I3 (values by key), I4 (one creator per store), I7 (a broken data file locks nobody in). Invariants of `factory/RULES.md`: none; no file under `factory/` changes.
variety: none -- no line of the factory's package changes; "what if the project is built another way" is answered by the keys and by pages the project rewrites.
Siblings, axis 1: covered. One reader (`project.py`), one creating function (`words.create_empty`) for stores and starters alike, one rule "exists, refuse".

| Check added or altered | Owner served | Class |
| --- | --- | --- |
| any target exists -> refused whole | data (code) | presence |
| linked worktree, no repository, no folder -> refused | data (code) | presence |
| session, chat language, product name | data (code) | shape |
| `forge_home`, `first_task` before an id is issued | data (code) | shape |

No check gets a stronger role than before. Direction of error: in doubt `start_project.py` writes nothing; `journal.py` issues no id, and every event is still written.

### Contradictions met, with the answer used

1. **The frame's list of starters lacks `forge/worklist-rows.yaml`.** The frame calls it a project file, so it never ships. Without it `worklist.py list` exits 2 (`store_or_none` returns "unknown -- rows file ...", and `cmd_list` gives 0 only to a note that starts with "no"), `check` exits 2, and `add` is refused. The brief asks that `worklist.py list` work after one run. Drafted: the run creates it too. Fork F1.
2. **"The 4 ties rows leave".** `journal.py` holds three. The fourth, `test_journal_dispatch.py::factory`, leaves with N4, which rewrites its one test (N4's spec, 7.1; N5's spec, contradiction 4). N7 drops three. If the fourth still stands when N7 is cut, N4 has not landed: stop and tell the Lead.
3. **The door in `project.py::DOOR`** offers "write a new one with start_project.py" for any unreadable data file. In a running project that tool refuses, because the stores exist, and the frame's door then says "or remove it yourself", which read alone could cost a work list. So the refusal also lists the targets that are **not** there, with the git command that restores them (2.3). `DOOR` itself is unchanged.
4. **`replay.py`** (found by N5): N5's card copies `forge/project` into its scratch repository, which also satisfies `journal.py`'s new read. N7 owes nothing there; its DoD runs `test_writers_model.py` to show it.

## 2. start_project.py

### 2.1 Command

```
python -B forge/tools/start_project.py --session S --chat-language L --product NAME [--root D]
```

| Argument | Rule | Refusal text |
| --- | --- | --- |
| `--session` | `journal.session_id(given)`: the flag, else `FORGE_SESSION` | that function's own two texts |
| `--chat-language` | required; `project.KEYS["chat_language"][0](value)` is empty | `--chat-language: must be two or three lower-case letters` |
| `--product` | required; `value.strip()` is not empty and `value.isprintable()` | `--product: must be a printable text that is not blank` |
| `--root` | default: the repository of the tool; made absolute | below |

The session is asked for because every single-writer tool asks for it (B14). It is not stored: no journal event means "project started", and the closed list does not grow. It stands in the printed next command.

Exit: **0** written; **2** refused, nothing written; **1** a write failed after the look (what stands is named). Every problem of one call is named at once through `words.refusal_text`. argparse names missing `--chat-language` and `--product` together, exit 2.

### 2.2 The root

| Root | Outcome |
| --- | --- |
| no such folder | exit 2, `<root> is no folder`; the other root and target checks are skipped, so a mistyped path never becomes a tree |
| linked worktree (`journal.linked_worktree` says `linked`) | exit 2, `root <root> is a linked worktree: <journal.door(root, "start_project")>` |
| in no repository (`journal.NO_REPO in why`) | exit 2, `<root> is not a git repository: run git init there first` |
| git absent or too slow (`unknown`) | the line `worktree not judged: <why>`, and the run goes on, as `journal.linked` does for every single-writer tool |
| repository with no commit | works |
| space or Cyrillic in the path | works; stdout and stderr are set to UTF-8 at the entry, as `journal.py` does |

`linked_worktree` is called once and its pair read; `journal.linked` is not used, because it hides `why`.

### 2.3 Targets and order

`TARGETS`, in the order of writing:

| # | Path | Written by |
| --- | --- | --- |
| 1 | `forge/worklist.yaml` | `worklist.create_empty(root)` |
| 2 | `forge/owner-words.yaml` | `words.create_empty(root)` |
| 3 | `forge/worklist-rows.yaml` (F1) | `words.create_empty(root, rel, text)` |
| 4 | `forge/BOOT.md` | the same |
| 5 | `forge/project/COORDINATOR.md` | the same |
| 6 | `forge/project/ROLES.md` | the same |
| 7 | `forge/project/PRINCIPLES.md` | the same |
| 8 | `forge/project/project.json` | the same |

- **Look.** `os.path.lexists` on all eight, so an empty file, a folder and a dangling link all count. If any exists: exit 2, nothing created, every existing one named:

```
refused, nothing written: 2 of 8 targets exist: forge/worklist.yaml, forge/BOOT.md
door: restore each from git, or remove it yourself
not there: forge/owner-words.yaml, ... -- in a project that has begun: git checkout HEAD -- <path>
```

  With all eight present the third line is left out. The three lines are one problem of the call.
- **The folder `logs/journal/` is no target** (fork F2): it is made after the look when it is absent and left alone when it stands.
- **Folders.** `os.makedirs(..., exist_ok=True)` for `forge`, `forge/project`, `logs/journal`.
- **Write.** Each file is opened with mode `xb` inside `create_empty`, so no file is ever overwritten, even when two runs race.
- **Why `project.json` is last.** Until it stands, every tool that reads a key says the data file is absent. A run cut half-way can therefore not pass for a started project.
- **A fault after the look** (`create_empty` returns a text, or `OSError`): the loop stops, exit 1: `not finished: <path>: <why>; written: <list or none>; remove what is written, then run again`. On an `OSError` the last clause is `remove what is written, and <path> if it stands, then run again`: the file may have been opened and not filled. When `create_empty` returns its text, the clause stays as above, since that file is another run's. Nothing is removed by the tool.
- **A cut** (the process dies): the next run is refused by the look, naming exactly what was written. A cut before the first file leaves at most empty folders, and the next run goes through.

### 2.4 The data file

`KEYS` of `project.py` gives the order and the empty values, so a key a later release adds is written too:

```python
VALUES = {"schema": "project/1", "forge_home": False, "first_task": 1,
          "secret_patterns": "forge/project/secret-patterns.yaml",
          "project_files": ["forge/project/**", "forge/BOOT.md", "forge/worklist.yaml", "forge/worklist-rows.yaml",
                            "forge/owner-words.yaml", "forge/baselines/**", "forge/specs/**", "forge/archive/**", "logs/**"]}

def data_text(product, language):
    given = dict(VALUES, chat_language=language, board_areas=[area(product)])
    doc = {key: given.get(key, [] if nullable == project.LIST else None) for key, (_, nullable, _) in project.KEYS.items()}
    return json.dumps(doc, ensure_ascii=False, indent=2) + "\n"
```

A new key that is neither a list nor nullable would become `null` here; test S1 turns red then, and the release that adds the key adds its value.

`area(product)` is one row (W-885ZSB): `{"id": "project", "label": <product>, "plan": "Plan: <product>", "epics": "Epics", "goal": "Goal: write it in forge/project/project.json, board_areas", "aim": "What the product is for: write it in forge/project/project.json, board_areas"}`.

The product's name stands only in this row, never in a page. A name such as `P5` or `W-12` inside `BOOT.md` would be read as a citation and turn `words.py check` red. In the row itself a name that holds `W-<n>` or `D-<n>` is read as a citation too: `words.py check` names the lines of `label` and `plan`. The name is not refused; the project words those two fields otherwise.

### 2.5 What it prints on success

```
started in <root>: 8 files
  forge/worklist.yaml
  ... (one line per target)
now: python -B forge/tools/project.py check
then: replace the lines in angle brackets in forge/BOOT.md and the pages of forge/project/
before the first commit: bring forge/project/secret-patterns.yaml; the commit hook refuses without it
before the first push: write forge/remote.json; the push hook refuses without it
first task: python -B forge/tools/dispatch.py new --session <S> ... (python -B forge/tools/dispatch.py form)
```

### 2.6 Functions taken from other nodes

| Function | Node | Signature and use |
| --- | --- | --- |
| `words.create_empty(root, rel=REG, text=None)` | N6 | `None`, or `<rel> exists: restore it from git, or remove it yourself`; mode `xb`; `OSError` passes through; it makes no folder |
| `worklist.create_empty(root)` | N6 | the same answer; the text is its own sealed `render([], [])` |
| `words.refusal_text(problems)` | exists | one text of all problems |
| `project.KEYS`, `project.LIST`, `project.read(root, keys, rev=None, out=print)` | N1 | the key table; the reader |
| `helpers.data_file(**changes)` | N2 or N4 | `{"forge/project/project.json": <text>}`, for tests |
| none | N4, N5 | no function; the walk W1 runs `session_start.py --root` and `dispatch.py new` |

Read on branch `w/t-11261ZSB`, whose code review is still running. If a signature changed at the merge, the builder follows the merged code and reports it.

## 3. The starters, whole

All are English whatever the chat language is (fork F3). None holds a `W-`, `D-`, `P<n>`, `t-` or `plan` citation, so `words.py check` finds nothing to resolve, also after N12 reads the pages of `forge/project/`.

**`forge/BOOT.md`**

```
# BOOT: what this project builds, how and why

This page is printed at the start of every session. Replace the lines in angle brackets; the two lines under the last heading stay as they are.

## What we build and why

<What the product is, for whom, and what makes it good: two or three sentences in the owner's own words>

## How we work

<What every change of this product keeps to, one line each>

## Decisions and state

decided by the owner: forge/owner-words.yaml
state: order, milestones and priority of work -- forge/worklist.yaml
```

The last two lines are the two that `words.py::EXEMPT` wants exactly once, bare and with no bullet.

**`forge/project/COORDINATOR.md`**

```
# The project's own rules for the coordinator

The start print names this page beside forge/COORDINATOR.md, and it is read whole with it. It holds only the duties that exist because of this product: its release, its measuring runs, its environments. A general duty stays in forge/COORDINATOR.md.

<One heading per duty, one line per rule>
```

**`forge/project/ROLES.md`**

```
# The project's own rules for each role

`dispatch.py new` prints the section of the dispatched role into the launch text. An empty section prints nothing. Write one rule per line under the role it binds; a rule for every role stands under Worker duties, which no dispatch prints and CLAUDE.md sends to.

## scout

## builder

## critic

## designer
```

The headings are `## Worker duties`, then one per role from `journal.ROLES`, in its order (the first by N10a's fork F6, ruled by the Lead 28.12.2026: a project's own rule for all roles does not go into a shipped page). The hint stands above the first heading, so it is never printed as a role's rule.

**`forge/project/PRINCIPLES.md`**

```
# The project's own principles

The general principles are in forge/PRINCIPLES.md. The project numbers its own from 101. The form of a line: a hyphen, a space, the letter P with the number, a colon, the principle in one sentence.
```

**`forge/worklist-rows.yaml`** (F1). `worklist.py add` asks for a kind, a topic, a source and a `--feature` that stand here, so one epic with one feature is the least that lets a card in. No label is read by code; three kinds are: `milestone`, `question` and `idea`, so these ids stay.

```
{"schema": "worklist-rows/1",
 "kinds": [
  {"id": "task", "label": "Task", "color": "#4caf7d"},
  {"id": "bug", "label": "Bug", "color": "#e5534b"},
  {"id": "idea", "label": "Idea", "color": "#5b8def"},
  {"id": "question", "label": "Question to the owner", "color": "#b07be0"},
  {"id": "milestone", "label": "Milestone", "color": "#c9a227", "queue": false}
 ],
 "topics": [
  {"id": "product", "label": "Product"},
  {"id": "rules", "label": "Rules"},
  {"id": "milestones", "label": "Milestones"}
 ],
 "sources": [
  {"id": "retro", "check": "path", "form": "logs/retro/<session>.md"},
  {"id": "critic", "check": "path", "form": "a verdict file path"},
  {"id": "owner", "check": "registry", "form": "W-<n>"},
  {"id": "snag", "check": "stem", "form": "a task id"},
  {"id": "session", "check": "stem", "form": "a journal file stem"}
 ],
 "epics": [
  {"area": "project", "id": "product", "label": "Product", "title": "Product", "goal": "Replace this row with the parts of the product.", "examples": "", "source": "forge/BOOT.md", "features": [{"id": "start", "title": "The first steps", "source": "forge/BOOT.md"}]}
 ]}
```

`area` equals the `id` of the one row of `board_areas`.

## 4. journal.py

### 4.1 Every place that names the project

| Place | Today | After |
| --- | --- | --- |
| `clone_ids`, the sources | `forge/worklist.yaml`, `forge/owner-words.yaml` | plus `forge/forge-words.yaml` when `forge_home` is true; signature `clone_ids(root, home)` |
| `issue`, the first number | only `--seed-from` | key `first_task` (4.2) |
| `issue`, refusal and docstring | `the old forge's logs/journal` | `an older journal's folder`; both doors |
| docstring of `clone_ids` (tie `measure`) | `measure/seeded fixtures carry invented ids` | `test fixtures carry invented ids` |
| docstring of `door` (tie `qafactory`) | `a cloud host has no C:/QAFactory path` | `a cloud host has no such path` |
| comment above `CLOSING` (tie `old-forge`) | `FR-1127 (carried, the Lead's decision t-2101): a ...` | `The Lead's decision t-2101: a ...` |
| docstring of `branch_in_main` (tie `old-forge`) | `(FH-3100, AR-27)` | `(AR-27)` |
| comment of `CAUSES` (tie `old-forge`) | `B18 FH-2110:` | `B18:` |
| `ROOT`, `EVENTS`, `ROLES`, `ID_PREFIXES`, `GIT_HOOKS`, the regexes | name the forge's own things | unchanged; no key |

Comments with `old rule <n>`, card and `L-` ids match no pattern of `names`; they are N14's leftovers.

### 4.2 The code

```python
def own_key(root, key):
    """One value of the project's data file, or Refused. Late import: hooks load this module where project.py is not beside it."""
    import project
    try:
        return project.read(root, (key,), out=lambda text: None)[key]  # faults of other keys: dispatch.py new prints them
    except project.Broken as exc:
        raise Refused("%s; no id is issued" % exc)
```

`issue(root, seed_from, loaded, session)` keeps its signature and its order: the session, an unreadable journal, then `clone_ids(root, own_key(root, "forge_home"))`, then the `issued` line. With an `issued` line the rest is as today, and `first_task` is not read: a fault in it never stops a running project. Without one, `first_number(root, top, seed_from)` answers (number, seed text):

| `first_task` | `--seed-from` | Outcome |
| --- | --- | --- |
| a number | absent | the larger of it and 1 + the largest id of the journals and `clone_ids`; no grep of tracked files; `seed` is `first_task <n>; largest t-<m> from <source>` |
| a number | given | `Refused`: `first_task is <n> and --seed-from is given: keep one; to seed from an older journal set first_task to null in forge/project/project.json` |
| `null` | given | today's road, unchanged |
| `null` | absent | `Refused`: `first issue: pass --seed-from <an older journal's folder>, or set first_task in forge/project/project.json to the first number` |
| absent, wrong type, 0, twice; the file unreadable | any | `Refused` with the reader's text |

`dispatch.py::prepared` already prints a `Refused` and exits 2 with no `prepare` line. `dispatch.py` does not change.

### 4.3 Lines that differ in this repository

Only the refusal `first issue: ...`, and it cannot appear here: this repository has `issued` lines. Every other line and refusal is identical. The number is identical too: the added source holds only ids that already stand in the journals.

### 4.4 A broken data file: which events still write

`journal.py` reads the file only while it issues an id. "Broken" is absent, empty, not JSON, over the limit, or a fault in `forge_home`.

| Call | Broken data file |
| --- | --- |
| `dispatch`, `return`, `reject`, `cap_warning`, `cut`, `refuse`, `ask_owner`, `session_end`, `hook_failed` and every other event but the two below; `read`, `open`, `rejects` | works as today; the file is not opened |
| `accept`, no branch `w/<task>` | works as today; the line `mechanism paths changed` may carry N5's tail |
| `accept`, a branch `w/<task>` | nothing written, "secret scan not judged": N4's scanner fails closed (frame 3.3) |
| `prepare` with no `--task` (a new id) | refused; `dispatch.py new` (N5) refuses first by its own keys |
| `prepare` with `--task` | the journal reads no key; `dispatch.py new` (N5) refuses |

So a session can always close, reject and report, and the repair of the file needs no journal line.

## 5. After one run: what works in the new project

Checked by the walk W1 on a root named `новый проект`, a repository with no commit. The general files that ship are not there before phase 3, so the test lays down two invented ones: `forge/PRINCIPLES.md` (`- P1: bake.`) and `forge/refs.json` (`{"card_id": "A<n>", "scan": [{"glob": "forge/*.md"}]}`). After row 2 the test runs `git add -A`: `words.py::rule_files` judges tracked files only, so without it the starters would pass unread. Nothing is committed.

| # | Command, each with `--root <the new project>` | Expected |
| --- | --- | --- |
| 1 | `project.py check` | exit 0; five lines `not there:` (`forge/baselines/**`, `forge/specs/**`, `forge/archive/**`, `logs/**`, the secret table), then `project: green, 23 keys` **[unrun]** |
| 2 | `session_start.py` with `{"source": "startup", "session_id": "s1"}` on stdin | exit 0; prints the BOOT page and names `forge/project/COORDINATOR.md`; no `product design:` and no `other repos:` line (N4's 5.2) **[unrun]** |
| 3 | `words.py check` | exit 0, `0 citations`, no `red:` **[unrun]** |
| 4 | `worklist.py check`, `worklist.py list` | exit 0, no `red:`; `list` prints nothing **[unrun]** |
| 5 | `refs.py check` | exit 0, `no cards yet: not judged` (N3, by the frame's text) **[unrun]** |
| 6 | `dispatch.py new` for a builder (`BASE` of `test_token_tools.py`, whose session is `s1`, plus `--owns "forge/x.py (new)"`) | exit 0, first line `task: t-1<tag of s1>`; the `prepare` line holds `"seed": "first_task 1; ..."` **[unrun]** |
| 7 | `journal.py --event dispatch --task <that id> --session s1 --note "role:builder handle:a"`, then `journal.py open` | exit 0; `<id>@s1` **[unrun]** |
| 8 | `worklist.py --session s1 add` with kind `task`, topic `product`, source `session:s1`, `--feature start`, `--title-ru`, `--text` and `--priority P1` | exit 0; `list` then names the new id **[unrun]** |
| 9 | `refs.py check` after row 8, and once more after a tracked page under `forge/specs/` with one card heading `A1` | exit 0 both times; the first prints `no cards yet: card ids not judged` (N3, 3.1) **[unrun]** |

If row 5 or 9 meets another text at the merge, the test takes N3's text and the builder says so. A row that exits otherwise is a finding for the Lead, not a changed expectation.

## 6. Edges

| Edge | Outcome | Test |
| --- | --- | --- |
| An existing target: file, empty file, folder; one, several, all | 2.3; the bytes of the old one unchanged, no other created | S2 |
| A run cut at each write | the next run names exactly the written ones | S3 |
| `forge/project` is a file; a write fails | exit 1, `not finished:` | S3 |
| Two runs at once | `xb`: the later one meets an existing file and stops, exit 1; nothing overwritten | S3 (the fault row is the same branch) |
| Linked worktree; no repository; no folder; no commit; space and Cyrillic | 2.2 | S4; the last two W1 |
| Git too slow | said, goes on | n/a: the branch of `linked_worktree`, tested with the journal |
| Bad session, language and product in one call | all named, exit 2, nothing written | S4 |
| Product with quotes, Cyrillic, `P5` | written as given in the row; `words.py check` stays green, except for a name that holds `W-<n>` or `D-<n>` (2.4) | S1 |
| `first_task` null here, set there; the seed of an older journal | 4.2 | J1; `test_journal_first_issue` stays |
| Two fresh clones, equal session tags | one id twice; nothing prevents it; `journal.py open` prints the collision (frame, section 5) | J3 |
| `clone_ids` reads the forge's words only at home | 4.1 | J1 |
| Events with a broken data file | 4.4 | J2 |
| The missing file's door names `start_project.py` | the reader's text reaches the refusal whole | J1 |
| Chat language other than `ru`, `en` | any code the reader takes is written; the pages stay English | S1 (`de`) |

**Battery `record-file`.** The one reader in these owns is `journal.own_key`, through `project.read`; the reader's own table is `test_project.py` (N1). `start_project.py` reads no record: it only looks whether a path exists.

| Battery row | `journal.py` |
| --- | --- |
| absent file | J1 |
| empty file; a very large file | J1, one row each: the same whole-file refusal |
| a key absent | J1: `forge_home` refuses with an `issued` line; `first_task` refuses only without one |
| a key null | J1: `first_task` legal; `forge_home` refused |
| a value of the wrong type | J1: `first_task: "1"` |
| a value out of range | J1: `first_task: 0` |
| a duplicate key; a row an older release allowed | n/a: one per-key fault of `load`, tested in `test_project.py`; here the same branch as the wrong type |
| an unknown extra key | J1: the id is issued, `journal.py` prints nothing about it |
| a new key through an existing reader | J1: both keys of this node are its rows |

**otherwise:** choices this node holds or reads.

| Choice | A case it does not name |
| --- | --- |
| `TARGETS` | another file under `forge/` or `forge/project/` is not looked at and not touched |
| the state of the root | a subfolder of a repository is taken as given, as `--root` is in every tool |
| the answer of git | "unknown" is said and the run goes on |
| `project.KEYS` | an added key gets `[]` or `null` (2.4) |
| chat language | any two or three letters; no list of languages |
| headings of `ROLES.md` | `Worker duties` first, then from `journal.ROLES`; a role added there gets a heading |
| events with a broken file | an event added to `EVENTS` writes: only the issue of an id reads the file |

Node on a harness no package file names (W-662LOQ): not a factory node. `start_project.py` names no harness; its last lines are commands any host runs.

## 7. Tests

New file `forge/tests/test_start_project.py`; the J rows stand in `test_journal_dispatch.py`. Strongest first.

- test: W1 the walk of section 5: an empty folder, `git init`, the command, then rows 1 to 9 as subprocesses, in one test. `CLAUDE_CONFIG_DIR` points into `tmp_path`, `FORGE_SESSION` is unset. Red when the rows file, the seal, one exempt BOOT line or `first_task` is missing.
- test: S2 parametrized over the eight targets and a pair: the target pre-placed as an empty file, one row as a folder, one with all eight: exit 2, each existing one named, the tree listing and bytes unchanged. Red when one target leaves the look.
- test: S3 for n in 0..7 the creating function raises `OSError` at write n: exit 1, `written:` lists the first n; the second run exits 2 naming exactly these n (n = 0: it goes through, exit 0). One row: `forge/project` is a file.
  The eight paths of S2 and S3 stand in the test as a literal list in the order of 2.3, never read from `TARGETS`.
- test: J1 table over (data file, an `issued` line or not, `--seed-from`, `forge-words.yaml` holding `t-900`): first_task 1 -> `t-1`; 1 with `t-40` in the journal -> `t-41`; 500 -> `t-500`; home true -> `t-901`, false -> `t-41`; both `Refused` texts of 4.2; the battery rows; the absent file's text names `start_project.py`.
- test: J2 with the data file absent and then `{`: `dispatch` on a prepared task, `return`, `reject`, `refuse`, `session_end`, and `accept` in a repository with no branch: exit 0, one line each; the lines equal those with a sound file but for `ts`.
- test: J3 two session ids with one tag (found by a loop over `s<n>` with `journal.tag_of`): `issue` in two fresh roots gives one id; both journals in one root: `open` prints `collision:`.
- test: S1 for `en`, `de` and a product `"П5" & P5`: `project.load(root)` gives the values of 2.4 with no problem; the row's label is the product; no page holds it; the headings of `ROLES.md` equal `Worker duties` and then `journal.ROLES`.
- test: S4 linked worktree, plain folder, absent folder: exit 2, nothing created; a bad session, `EN` and a blank product together: three problems in one text.
- test: H1, `test_journal_home_keys` in `test_home.py`: `journal.own_key(ROOT, "forge_home") is True` and `first_task` is `None` in the real data file.

Existing rows that change, in `test_token_tools.py`: the roots of `test_issue_takes_clone_sources`, `test_issue_unreadable_source_refuses`, `test_issue_tagged_two_clones_same_number_different_tags` get `helpers.data_file()` (its `GOOD` has `forge_home` true and `first_task` null), or every issue is refused. `test_issue_takes_clone_sources` changes no expected number. `test_issue_tagged_ids_in_and_clone_ids` calls `clone_ids(root, False)` and keeps its expected value. In `test_journal_first_issue` the row with no seed keeps `first issue: pass --seed-from`; seven roots come from `repo`, which carries N5's data file; the root with no repository gets `helpers.data_file()` from N5 or, if not, from this builder: without it the row refuses for another cause than its own. `test_dispatch_paths.py`: its first-issue root gets the file from N5; if not, the builder adds it there.

What each test file opens (the builder confirms by an audit hook that logs every open under the repository, as N13's review did):

| File | Opens |
| --- | --- |
| `test_start_project.py` | its own trees; the real tools and hooks it runs; `BASE`, `run` from `test_token_tools.py`; no project file. No test calls the tool without `--root` |
| `test_journal_dispatch.py` | its own trees; the real `journal.py`, `project.py`, the scanner; no project file after N4 |
| `test_token_tools.py` | as N4 and N5 leave it; nothing new |
| `test_home.py` | the real `forge/project/project.json`, named at H1 |

## 8. Estimates (nonblank lines, `estimate`)

| File | Added / removed |
| --- | --- |
| `start_project.py` | 135 (about 55 of them the starter texts) |
| `journal.py` | 32 / 12 |
| `forge/mechanisms.json` | 1 row |
| `forge/baselines/ties.json` | 3 rows out |
| `test_start_project.py` | 85 |
| `test_journal_dispatch.py` | 50 |
| `test_token_tools.py`, `test_home.py` | 12 |

About 168 code lines against 147 test lines. If the tests outgrow the code, S4 and S1 shrink first. Command: `git diff --stat main...w/<task>`.

Mechanism row of `forge/tools/start_project.py`: protects "a new project gets its data file, pages and empty stores in one run, and nothing that exists is overwritten"; origin "L-705ZSB, the extract spike of 27.12.2026"; cost "about 135 nonblank lines, one run per project"; pays "whoever starts a project"; detector "`test_start_project.py`, in the CI job `tests`"; skip "nobody has to run it: a project may write the files by hand, `project.py check` judges them".

## 9. Readers

The Lead's list (28 names, `forge/specs/recon/20261228-L-705ZSB-n7-readers.md`).

| Reader of `journal.py` | Answer |
| --- | --- |
| `dispatch.py` | unchanged: calls `issue` with the same four arguments and prints `Refused` |
| `words.py`, `worklist.py`, `retro.py`, `forge/hooks/_io.py`, `budget.py`, `dispatch_line.py`, `session_start.py`, `measure/tools/calibration.py` | unchanged: they use the loaders, the lock, the id forms, `states`, `linked_worktree`; none calls `issue` or `clone_ids` |
| `replay.py`, `test_writers_model.py`, `forge/models/writers/Journal.tla`, `joint.json` | unchanged: the seed line there is `issued`; the data file comes with N5's copy |
| `forge/baselines/ties.json` | changed: three rows out |
| `forge/baselines/suppress.json` | unchanged: three `noqa` before and after |
| `forge/mechanisms.json` | changed: one row added; the rows naming `journal.py` stay true |
| `test_token_tools.py` | changed: section 7 |
| `test_dispatch_line.py`, `test_dispatch_paths.py`, `test_hooks.py`, `test_start_tools.py` | unchanged; fixtures that copy `journal.py` alone hold because the import of `project` is late |
| `.claude/settings.json`, `session-handoff/SKILL.md`, `CLOUD.md`, `COORDINATOR.md`, `calibration.md`, `carriers.json`, `refs.json` | unchanged: they name the command or the store |

Blind spots, by Grep: pattern `clone_ids|journal\.issue|seed_from|seed-from|\bissue\(|first issue|"issued"` over the `.py`, `.md`, `.json`, `.tla`, `.toml` files of `forge/tools`, `forge/hooks`, `forge/tests`, `forge/board`, `forge/models/writers`, `measure/tools`, `measure/tests`, `.claude`, `.codex`: 49 lines in 6 files; outside `journal.py` and tests only `dispatch.py` (three) and the seed line of `replay.py`.

Readers of the files `start_project.py` creates: each tool of section 5; `board/serve.py` and `digest.py` (rows, areas, stores); `pre-commit` (the secret table's key); `carry.py` (rows; not run there, `carry_ledgers` is `null`). All unchanged.

## 10. Builder's card

One card: the two parts meet in the walk, and together they stay under one builder's size. If it does not fit, commit 2 is a card of its own (owns `journal.py`, `test_journal_dispatch.py`, `test_token_tools.py`, `test_home.py`, `ties.json`) and goes first.

- after: N6, N4, N5, N3 merged. Without N3, row 5 of the walk is red.
- owns: `forge/tools/start_project.py` (new), `forge/tools/journal.py`, `forge/tests/test_start_project.py` (new), `forge/tests/test_journal_dispatch.py`, `forge/tests/test_token_tools.py`, `forge/tests/test_dispatch_paths.py` (the first-issue root only), `forge/tests/test_home.py`, `forge/baselines/ties.json`, `forge/mechanisms.json`
- commits: 1) the data file in the fixtures of section 7, tools unchanged, tests green; 2) `journal.py` with J1 to J3 and H1, and `ties.py --update` in the same commit (three rows out); 3) `start_project.py`, its mechanism row, S1 to S4 and W1; 4) after main is merged in, `ties.py --home`, and `--update` only if it names a stale row.
- narrow commands:
  - `python -B -m pytest -q forge/tests/test_start_project.py`
  - `python -B -m pytest -q forge/tests/test_journal_dispatch.py`
  - `python -B -m pytest -q forge/tests/test_token_tools.py -k "issue or journal or clone or prepare"`
  - `python -B -m pytest -q forge/tests/test_writers_model.py`
  - `python -B -m pytest -q forge/tests/test_home.py -k journal_home_keys`
  - `python -B -m pytest -q forge/tests/test_dispatch_paths.py -k duties`
  - `python -B forge/tools/ties.py --home`
- not done by the builder: running `start_project.py` without `--root`, or on this repository.

**Trying the change of `journal.py` with no line in the live journals.** Every session runs the file of the main checkout; the branch changes only the worktree's copy.
1. Tests write under `tmp_path` alone.
2. Before and after: a scratch repository in `scratchpad/<task>-1` with a sound data file, a journal with one `issued` line, a prepared, an open and a closed task. Its byte copy is given to the base's `journal.py` and to the branch's, each with `--root` on its own copy and the same calls: every event of 4.4, `accept --run "exit 0"`, one refusal of each kind, `open`, `read`, `rejects`. The two outputs are compared with `ts` and the root path masked. Expected: no difference.
3. On the live journals only `open` and `read --last 5`, from the worktree's copy with `--root C:/QAFactory/forge2-repo`: they write nothing.
4. The hand-back names the count and the size of `logs/journal/*.jsonl` lines carrying the builder's task before and after: only the Lead's own.

DoD:
- the six pytest commands green, `ties.py --home` green with three rows fewer;
- the comparison of step 2 with no difference;
- the nine rows of section 5, each with its real output beside the expected one;
- mutations, each red once: a target taken out of the look (S2); `project.json` written first (S3); `home` ignored in `clone_ids` (J1); `own_key("first_task")` read before the `issued` test (J1);
- what each test file opens (section 7).

## 11. Forks (questions)

- **F1. `forge/worklist-rows.yaml` has no creator.** (a) `start_project.py` writes the general starter of section 3 -- recommended and drafted: without it `worklist.py list`, `check` and `add` stop in a new project. (b) Phase 2 ships a general default under another name, and `worklist.py` falls back to it: a second road and a change in N6's tool. (c) `worklist.py` works without the file: every check of kind, topic and feature goes silent.
- **F2. A `logs/journal/` that already stands.** The frame lists it among what the run creates, and says any existing target refuses. The hooks write into that folder: `pre-commit` and `pre-push` journal their refusals there, so it can stand before the first run. (a) The folder is no target: made when absent, else left alone; `first_task` takes the larger number, so old lines do no harm -- recommended and drafted. (b) It refuses when it holds a `.jsonl`: stricter, but one refused commit in a fresh repository would bar the start.
- **F3. Language of the starters.** (a) English for every chat language -- recommended and drafted: the pages are rules read by agents, one text per page, and the project rewrites them. Effect: in a project with `ru` the board shows English labels inside its Russian screen until someone edits two data files. (b) A Russian set beside the English one: two texts to keep alike, and every third language still gets English.
- **F4. `forge/remote.json`.** The frame keeps it as a project file, and `pre-push` refuses without it; no node creates it for a new project. (a) `start_project.py` names it in its last lines and phase 3's install writes it -- recommended and drafted: the address of the repository is not known at the start. (b) The run writes one from `git remote get-url origin`: it guesses values that open the push.

Ruled by the Lead, 28.12.2026, the owner away, until the Architect's check: (a) in all four.

## 12. Small choices closed by the designer

- A folder outside any repository is refused: "restore it from git", the hooks and the worktrees all need one, and the door is one command.
- `project.json` is written last; the tool removes nothing after a fault.
- The product's name stands in the data file only.
- `first_task` and `--seed-from` together are refused, not resolved: ignoring the flag could issue numbers the older journal already holds.
- The `seed` field keeps its place in the first line and says which rule gave the number.
- `journal.py` stays silent about faults of keys it does not read: `dispatch.py new`, its only caller here, prints them.
- No real-tree row for `start_project.py` in `test_home.py`: a defect there would write into the live repository.

## 13. Reading trail

- Whole: both parts of the frame, `journal.py`, `project.py`, `project.json`, `BOOT.md`, `test_journal_dispatch.py`, `helpers.py`, the extract spike, the readers file.
- On the branch of N6, in part: `words.py` (registry, `check`, BOOT, principles, `create_empty`, `append`), `worklist.py` (stores, `create_empty`, `store_or_none`, `cmd_list`, `cmd_check`).
- In part: N5's spec (sections 1 to 8), N4's spec (5 and 6; the rest by Grep), N15's, N1's, N13's and N6's specs (Grep), `test_token_tools.py` (head, first issue, clone sources, id grammar), `dispatch.py` (context, `prepared`, `new`, `main`), `ties.py` (head), `worklist-rows.yaml` (1-30), `refs.py::load_cfg`, `pre-push` (Grep `remote.json`), `test_project.py` (`GOOD`, by Grep).
- Measured by Grep: users of `clone_ids` and `issue` (section 9); the ties rows of the node's files (`baselines/ties.json`: three of `journal.py`, one of `test_journal_dispatch.py`).
- Not read: N3's draft (being written), the bodies of `refs.py::check` and `session_start.py::body`, `worklist.py::cmd_add` beyond its required fields. Rows 2, 5 and 8 of section 5 rest on them and are marked.

similar: a project file that the frame lists and no node creates (`worklist-rows.yaml`, `remote.json`) is one class: the list of project files in section 2 of the frame should be walked once for "who creates it in a new project"; the rest of it (`baselines/*`, `specs/`, `archive/`, `ci.yml`) is made by each tool's `--update`, by use, or by phase 3. A door that sends to a tool which then refuses (`project.py::DOOR`) is the second class.
friction: N3's draft does not exist yet, so the walk's `refs.py` row rests on the frame's sentence alone; the brief counted four ties rows by file, one of which N4 takes.
