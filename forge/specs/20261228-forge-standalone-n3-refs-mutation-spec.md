# N3: refs, rule cuts, the mutation probe, the band and the other vendor read the project's keys (L-705ZSB, t-11275ZSB)

designer: this file; fix round by the Lead, 28.12.2026, after the plan review `reviews/20261228-forge-standalone-n3-refs-mutation-review.md` (findings 1-9)
Frame: `20261227-forge-standalone-phase1-frame-spec.md` (section 7, row N3; section 9, Q2) and its part 2 (3, 3.1, 3.2, 5, 6, 8, Notes). Built on the drafts of N2, N5 and N6. None is reopened.
Память: новый проект начинается одной командой; пустые хранилища; первая карточка / start a new project; create empty stores; refs on an empty project; mutation Go root -- ничего по теме узла (a miss is no proof); W-885ZSB is another node's
manifest-skip: factory answers (`project differs:`, `free agent:`) -- the node touches no file under `factory/`

The designer had no shell. Every claim about what a command prints is `estimate, not verified` or stands in the DoD as a command to run.

## 1. Scope, invariants, variety

After N3 none of the five tools names this project. `refs.py`, `rule_cuts.py` and `mutate_once.py` take folders from the key `code`; `band.py` takes `price_module` and `rates`; `other_vendor.py` takes `other_vendor_adapter`. The two split tables are read joined. Here every tool judges what it judges today.

variety: none -- the factory's package does not change (frame, section 1). Invariants of `factory/RULES.md`: none touched.
Invariants of the frame: I1 (outside the home the shipped code's card lines and records are not judged), I2 (section 7), I3 (no constant and no default holds a project path), I4 (one reader `project.read`, one joiner `project.rows`, one function from rows to paths `project.paths`).

Reading of a non-goal, the same as N2's: N8 moves the rows of `refs.json` and `rule-cuts.json` into twins; N3 turns its tools' reads to the joiner. Until N8 no twin exists and the joiner returns the general file.

| Check altered | Owner served | Class |
| --- | --- | --- |
| `refs.py check`: card ids and card lines outside the home | data (code) | xref |
| `refs.py::words_findings`: line references per registry | data (code) | xref |
| `rule_cuts.py`: what counts as a tool file of `rule-to-code:` | data (code); whether the code holds the rule is the critic's | presence |
| `mutate_once.py`: which files may be probed | data (code) | safety (it writes the file it probes) |

Direction of error. `refs.py` becomes more lenient, but only where `forge_home` is false; here nothing is skipped. `rule-to-code:` errs red: a file outside the rows covers nothing. No function takes a more consequential role.

## 2. Constants that name the project

| Tool | Constant or text today | Replaced by |
| --- | --- | --- |
| `refs.py` | `CODE_DIRS` | `code`, word `refs` |
| `rule_cuts.py` | `CODE` | `code`, word `rule-code`, read at HEAD |
| `mutate_once.py` | `PY_DIRS` | `code`, word `mutate-python` |
| the same | `"factory"`, `factory/go.mod`, `factory/` in two messages and in the help of `--package` | `code`, word `mutate-go`; the help says "relative to the Go module's folder" |
| `band.py` | `measure/tools` on `sys.path`, `import price`, the comment beside it | `price_module` |
| the same | `measure/rates.yaml` (path and text), `price.RATES` | `rates` |
| `other_vendor.py` | `ADAPTER` | `other_vendor_adapter` |

They stay, because they name the forge or a host: `refs.HEAD_FILE`, `SKIP_DIRS`; `rule_cuts.REL`, `ORIGINS`; `other_vendor.ROLE`, `REVIEWS`, `.codex/agents/critic.toml`; `band`'s `forge/hooks` on `sys.path`. No name in these tools lacks a key. `refs.py` reaches one more through `words.PLAN` (N14's key `plan_page`), see 3.1.

The words of `uses` against the constants, by reading `project.json`:

| Word | Paths | Against today |
| --- | --- | --- |
| `refs` | `forge/tools`, `forge/hooks`, `forge/board`, `measure/tools`, `forge/mods`, `factory/tools`, `factory/cmd` | less `factory/hooks/` |
| `rule-code` | the same without `forge/mods` | less `factory/hooks/` |
| `mutate-python` | `forge/tools`, `forge/hooks`, `forge/board`, `measure/tools` | the same, same order |
| `mutate-go` | `factory` | the same |

`factory/hooks/` is not a folder here (Glob: no file), so no list of files loses one. `CODE_DIRS` also judges paths that a card's `- owns` line **names**, existing or not. Eight `- owns` lines hold that folder (Grep). Five of them also name a path under `factory/tools` or `factory/cmd`. The other three stand in `forge/archive/`, in files with no card heading, where `owns_lines` reads nothing. So the output of `refs.py cards` does not change; section 7 checks it.

## 3. `forge/tools/refs.py`

`import project`, `import ties` at the top (`ties.py` imports `ratchets` and `project`, not `refs`); neither line carries `# noqa`: lint accepts them, and the suppress baseline must not grow.

### 3.1 The states of `check`

`check` reads `KEYS = ("forge_home", "project_files", "code")` through `ratchets.settings(root, KEYS, notes.append)` (N2), after `load_cfg`. A fault is exit 2 with the key's name; faults of other keys are note lines.

| Home | Card headings | Records | Outcome |
| --- | --- | --- | --- |
| true | some | any | as today |
| true | none | any | today's "cannot judge", exit 2 |
| false | none | none | the line `no cards yet: not judged`, exit 0, no last line `refs: green`; nothing else is read |
| false | none | some | the note `no cards yet: card ids not judged`; card ids in texts and in card lines are left out; everything else is judged |
| false | some | any | all judged, but for the card lines and shipped records below |

- A **record** is a line of `worklist.py ids` or a record of `forge/owner-words.yaml`. `has_record(root)`: the project's registry through `words.read_half(root, words.REG)` when the file is there (an error is `Cannot`), or `list_ids(root)` not empty. It runs only outside the home with no heading, so here no process is added.
- **Card lines** (`card_line_findings`). At home every code file owes one, as today. Outside, by `owes_card(own, rel)`: the file is not general, and it stands under, or is, a path of a `code` row with the word `refs` (fork F1): `owes_card` returns true at home, else `not general and project.covers([p + "/**" for p in project.paths(own["code"], "refs")], rel)`; `**` also stands for no part, so a row that names one file holds that file. General means `project.covers(ties.GENERAL, rel) and not project.covers(own["project_files"], rel)`. When no row has the word `refs`, one note: `card lines not judged: no code row with the word refs`.
- With no heading, `card_line_findings` leaves out its last list (card ids with no heading); a missing card line and an `L-` id are still judged. `key_findings` leaves out the kind `card`.
- **Plan keys.** Outside the home `words.plan_key_ok` answers `None`, because no other project has this repository's plan. There the key is not judged, with one note `plan keys not judged: this project keeps no plan page`. At home the refusal stays.

`Ctx` gains `home=True` and `notes`; `ctx.heads` empty is the state "no cards". `legacy_row` and the importers keep the defaults.

`check` stays under `crap_limit` (20) through one helper, called right after the headings: `if not something_to_judge(root, own, heads, notes): return None, notes`. `main` prints the notes and, when the first value is `None`, returns 0 with no last line.
```python
def something_to_judge(root, own, heads, notes):
    """False outside the home with no card and no record; notes name what is left out; no card at home is no verdict."""
    if heads and own["forge_home"]:
        return True
    if own["forge_home"]:
        raise Cannot("forge/specs/ and forge/archive hold no card heading: never green on no data")
    if not heads and not has_record(root):
        notes.append("no cards yet: not judged")
        return False
    if not heads:
        notes.append("no cards yet: card ids not judged")
    if not project.paths(own["code"], "refs"):
        notes.append("card lines not judged: no code row with the word refs")
    return True
```
The docstring's "no card headings" becomes "no card headings at home".

### 3.2 `words_findings(ctx)`

```python
    halves, err = words.read_halves(ctx.root)
    if err:
        raise Cannot(err)
    pinned = pinned_sources(ctx.root)
    places = [(words.REG, halves.own)] + ([(words.FORGE_REG, halves.forge)] if ctx.home else [])
    return ["%s: %s: %s: line reference %s%s" % (rel, r.get("id"), k, tok, words.twin_note(k, tok, ctx.root))
            for rel, records in places for r in records
            for k, tok in words.line_refs(r, ctx.root, pinned, lambda t: line_ref_tokens(t, ctx.aliases))]
```

- Each finding names the registry the record stands in. A record that a cut `promote` left in both files is named in both, which is where it stands.
- Outside the home a shipped record is history and is not judged (frame, section 4).
- The guard in front stays: no `forge/owner-words.yaml`, no finding. `words.py check` is the tool that refuses its absence.

### 3.3 The table and the folders

- `load_cfg(root)`: `cfg = ratchets.table(root, "forge/refs.json")` in place of `read_json`. The rest of its body stays, "not an object" included. It reads no key, so `line_ref_tokens` with no aliases, called by `words.py add` and `worklist.py`, still works beside a broken data file.
- `base_findings`: `doc = ratchets.table(root, "forge/refs.json", base, notes.append)`; `None` is "born", as today.
- `card_dirs(root, out=print)`: `tuple(p + "/" for p in project.paths(ratchets.settings(root, ("code",), out)["code"], "refs"))`.
- `card_states(root, cfg=None, dirs=None)`: `dirs` defaults to `card_dirs(root)` and takes the place of `CODE_DIRS`. An empty tuple is legal: then only `code_kinds` decides.

**`carry.py`, two lines (its owner N8 comes later).** `late --since <ref>` runs `built_of(tmp)` on an unpacked older tree. A commit from before N1 holds no data file, and the run would stop with exit 2. So `built_of(root, dirs=None)` passes `dirs` on, and `late_since` takes `refs.card_dirs(root, str)` before its `try` (a fault of the live file must not be named as the ref's) and passes it with `tmp`: both trees are judged by one list, as with the constant.

## 4. `forge/tools/rule_cuts.py`

- `config_of(doc)` keeps the loop over `CHECKS` and its message. The JSON step goes. `run` begins with `doc = ratchets.table(a.root, REL, "HEAD", str)`; `None` is today's refusal `<REL>: absent at HEAD`. The base: `old = ratchets.table(a.root, REL, base)`. `raised` compares joined documents, so a row that moves to a twin is no changed setting, and a lost twin is one.
- The folders are read only when the log holds `rule-to-code:`, the one case that needs them, and from the commit, as all of this tool's inputs:

```python
def code_dirs(root):
    """The folders whose changed file may take a rule over: the code rows at HEAD with the word rule-code."""
    try:
        found = project.read(root, ("code",), "HEAD")
    except project.Broken as exc:
        raise ratchets.Refuse(str(exc))
    if found is None:
        raise ratchets.Refuse("%s: absent at HEAD" % project.REL)
    return project.paths(found["code"], "rule-code")
```

- `changed(root, base, dirs, head="HEAD")`: with no `dirs` it returns an empty set **before** calling git, because `git diff` with an empty path list prints every file.
- With no folder, `run` prints `rule-to-code not judged: no code row with the word rule-code` before the verdict; the cut stays red.
- `refusal`: the test becomes `to not in changed`. `changed` already holds only files under the rows, so the second test by prefix goes, and the core `judge` keeps its signature.
- `walk`, `in_set`, `CHECKS`, `REL`, read by `carry.py`, do not change.

## 5. `forge/tools/mutate_once.py`

The data file is that of the review tree (`--root`): the probe judges the commit in that tree, and its rows say what is code there.

```python
KIND = {"mutate-go": ("Go", "holds go.mod"), "mutate-python": ("Python", "holds the tools")}


def roots_with(root, word):
    """The folders of the code rows with the word, in the review tree; refused by name when no row has it."""
    found = project.paths(project.read(str(root), ("code",))["code"], word)
    if not found:
        raise ValueError("no %s root: no code row of %s has the word %s, nothing was probed (door: add the word to the row of "
                         "the folder that %s)" % (KIND[word][0], project.REL, word, KIND[word][1]))
    return found
```

**Go with no Go root: decided.** The help always offers Go, since `--help` reads no file. A `.go` target is then refused with the line above and `outcome: invalid`, exit 2. It is not "not judged, exit 0": exit 0 of this tool means a mutant was killed or survived, and a critic would take silence for a probe.

- `go_paths`: `roots_with(root, "mutate-go")`; the target through `inside`; the module is the longest listed folder that holds it, so two Go modules work. None holds it: `--target must name production Go source in <root>/[, <root>/]`. Then, with the module's path in place of the constant: `<module>/go.mod is required`, the `--package` test and the rest as today. With two faults at once the first one named may differ from today.
- `py_paths`: `dirs = roots_with(root, "mutate-python")` in place of `PY_DIRS`, in the test and in the message; the test is `project.covers([d + "/**" for d in dirs], rel)`, so a row that names one file is probed.
- `main` catches `project.Broken` beside `ValueError`: `probe: <file>: key code: ...`, `outcome: invalid`, exit 2. Faults of other keys are printed as lines above the outcome.
- The file is run as a program from its own folder, so `import project` needs no path.

## 6. `band.py` and `other_vendor.py`

### 6.1 `band.py`

The import of `price` at load time goes: `archive.py`, `memory.py`, `trail.py`, `retro.py` and `calibration.py` import `band` only for `transcripts` and `config_base` and need no price. `forge/hooks` stays on `sys.path`. New at the top: `import project`, `import ratchets` (both came with `price` until now).

```python
Prices = collections.namedtuple("Prices", "module rates table why")  # table: rates as the project writes it


def load_price(root, rel):
    """(module, why): a module with bucket and compute that refuses by ratchets.Refuse; never raising, the pane must stand."""
    path = os.path.join(root, *rel.split("/"))
    sys.path.append(os.path.dirname(path))  # its own neighbours; appended: no name of ours changes its meaning
    try:
        spec = importlib.util.spec_from_file_location("project_price_module", path)
        module = importlib.util.module_from_spec(spec)
        sys.modules[spec.name] = module  # under a name of its own: a dataclass looks its module up here
        spec.loader.exec_module(module)
        if callable(module.bucket) and callable(module.compute):
            return module, ""
        return None, "price_module %s: bucket and compute must be functions" % rel
    except (Exception, SystemExit) as exc:
        return None, "price_module %s cannot be loaded (%s)" % (rel, type(exc).__name__)


def prices(root):
    try:
        own = project.read(root, ("price_module", "rates"), out=lambda text: print(text, file=sys.stderr))
    except project.Broken as exc:
        return Prices(None, None, None, "; ".join(str(exc).splitlines()))
    for key, thing in (("price_module", "price module"), ("rates", "price table")):
        if own[key] is None:
            return Prices(None, None, None, "this project keeps no %s: not judged" % thing)
    module, why = load_price(root, own["price_module"])
    return Prices(module, os.path.join(root, *own["rates"].split("/")), own["rates"], why)
```

- `report(sid, root, tmp, prices)`, `money(buckets, prices)`, `rates_tag(prices)` take the tuple; the global `price` goes. `money`: no module gives `{"no_rates": prices.why}`; the text `no measure/rates.yaml` becomes `"no %s" % prices.table`, byte-equal here. `except price.ratchets.Refuse` becomes `except ratchets.Refuse`, the same class.
- `rates_tag` keeps its form (`os.stat(prices.rates or "")`, flags `:p` and `:-`), so the state files of today stay valid.
- `main`: `report(sid, base, tempfile.gettempdir(), prices(ROOT))`.

**Exit code.** 0 with one JSON line for every state of the two keys and of the module's file; an error other than `ratchets.Refuse` inside a loaded module's own functions stays a traceback, as today (section 12). A broken key, a null key, a missing module and a missing table all give the tokens and one `no_rates` text, which the pane prints once ("цена: нет тарифов -- ..."). This is the one tool of the node that does not stop on its own broken key: it is a status line, and it stands beside the hooks of 3.3 of the frame. A fault of another key goes to stderr, since the pane reads stdout as JSON and shows stderr only on a failure.

| `price_module` | `rates` | `no_rates` |
| --- | --- | --- |
| null | any | `this project keeps no price module: not judged` |
| set | null | `this project keeps no price table: not judged` |
| set, file absent or broken | set | `price_module <path> cannot be loaded (<fault>)` |
| set | set, file absent | `no <rates>`, as today |
| a fault of either key | | the reader's text with the key's name |

With no usage line in the transcript there is no bucket and no price field, as today.

### 6.2 `other_vendor.py`

```python
def adapter(root):
    """The head of the adapter's argv, a Python program of this checkout; refused when the project keeps none."""
    key = "other_vendor_adapter"
    try:
        path = project.read(str(root), (key,), out=lambda text: print(text, file=sys.stderr))[key]
    except project.Broken as exc:
        raise Stop(2, str(exc)) from exc
    if path is None:
        raise Stop(2, "%s is null: this project keeps no adapter for another vendor, no session was run" % key)
    if not Path(root, path).is_file():
        raise Stop(2, "%s: %s is not there, no session was run" % (key, path))
    return [sys.executable, "-B", str(Path(root, path))]
```

`review` calls `head = adapter(ROOT)` right before `ready`, so nothing is built and no session is spent; `session` takes `head`. It reads the data file of the tool's own checkout, not of `--root`: the adapter was and is the program beside the tool. The docstring's line for exit 2 gains "or no adapter".

**Exit 2, not 0** (fork F2): exit 0 is documented as "a part was written", and the skill's reader would count a review that never ran.

## 7. Before and after

Run in one worktree at the merge-base `B` and at the branch head `H`, from its root. `diff` of the two outputs is empty but for the last column. None was run by the designer (`estimate, not verified`).

| Tool | Command | May differ |
| --- | --- | --- |
| refs, files read | command R, piped through `sort -u` | the new test file; `project.json` is not in it |
| refs, cards | `python -B forge/tools/refs.py cards` | nothing |
| refs, unjudged cards | `python -B -c "import sys; sys.path.insert(0,'forge/tools'); import refs; print(sorted(refs.card_states('.')[1]))"` | nothing |
| rule_cuts, rule files | `python -B -c "import sys,json; sys.path.insert(0,'forge/tools'); import rule_cuts as c; print('\n'.join(sorted(c.trees('.', ['HEAD'], json.load(open(c.REL, encoding='utf-8'))['files'])[0])))"` | nothing |
| rule_cuts, tool files | command C | the new test file is not in it; nothing |
| mutate_once | at `B`: `print(m.PY_DIRS)`; at `H`: `print(m.roots_with('.', 'mutate-python'), m.roots_with('.', 'mutate-go'))`, both after `import mutate_once as m` | the same four folders in order, and `factory` |
| band | `python -B forge/tools/band.py <id of a finished session>`, `TEMP` and `TMP` set to a new empty folder on each side | nothing, the price included |
| other_vendor | at `B`: `print(o.ADAPTER)`; at `H`: `print(o.adapter(o.ROOT))` | nothing |

Command R:
```
python -B -c "import sys; sys.path.insert(0,'forge/tools'); import refs, ratchets as r; k=r.text_file; r.text_file=lambda root,rel:(print('read: '+rel),k(root,rel))[1]; sys.exit(refs.main(['check','--base','<B>']))"
```
Command C lists every file under the folders, by a diff against git's empty tree:
```
python -B -c "import sys; sys.path.insert(0,'forge/tools'); import rule_cuts as c; e='4b825dc642cb6eb9a060e54bf8d69288fbee4904'; print('\n'.join(sorted(c.changed('.', e))))"
```
At `H` its last call is `c.changed('.', e, c.code_dirs('.'))`. Positive control: the list holds `forge/tools/refs.py`.

## 8. Edges and tests

New file `forge/tests/test_project_tools.py` (card line `L-705ZSB`): what the five tools do with the data file. It uses `helpers.data_file(**changes)` and `helpers.CODE` of N2 (product `bakery`, measuring folder `scales`).

Card A
test: S1 `refs.py check` outside the home, one table (`forge_home: false`, the shipped file `forge/tools/a.py` with the line `# card: B1`): no heading and no record: 0, the line, no `green`; an owner word and no heading: 0 with both notes though a text cites a card id without a heading and `plan 3.1`; the same with a line reference in a text: 1; a work-list record and no heading, a text citing an `L-` id the list lacks: 1; a first card `### B7` and no `B1`: 0; the same with a text citing a card id without a heading: 1; at home with no heading: 2
test: S2 outside the home with a card: `scales/tools/x.py` with no card line: 1; `notes/x.py`, under no row with `refs`: 0; `forge/project/x.py` with a row for `forge/project`: 1; `code: []`: 0 with the note; a row that names the file scales/weigh.py itself, no card line: 1
test: S3 `words_findings`: a line reference in a record of each registry: at home both findings, each with its own file's name; outside only the project's; the forge's file absent: as today; the forge's file broken: 2 naming it
test: S4 `rule-to-code:` in one small repository: a changed file under `scales/tools` covers the cut, 0; a changed `notes/x.py` does not, 1; `code: []` at HEAD: 1, `not read`, and the line `rule-to-code not judged: no code row with the word rule-code`; the data file broken at HEAD and no such line in the log: judged as usual
test: S5 twins, both tools: a twin with an `allow` row and a `files` row, equal to the joined base: 0 for `refs.py check --base` and `rule_cuts.py`; the twin deleted at HEAD: `refs.py` 1 by the finding the row covered, `rule_cuts.py` 1 with `files key changed`; the same row in both halves: 2 naming both files
test: S6 the five tools by three faults: no file; the tool's key of a wrong type; an unknown extra key: the outcomes of the table below; its other rows stand in `test_project.py::test_load_battery`
test: S7 `card_states(root, dirs=...)` on a tree with no data file (`test_refs.py` has rows for `cards`)

Card B
test: M1 `mutate_once.py`: a `.go` target with no `mutate-go` row and a `.py` target with no `mutate-python` row: 2, the words of section 5, no `control:`, bytes unchanged; two Go roots, one inside the other: the package is taken in the inner one; a row that names one .py file: that file is probed; `--help` in a tree with a broken data file: 0
test: B1 `band.main` on an invented root, a table over the rows of 6.1 but "set, null": exit 0, one JSON line on stdout, tokens there, the text; an invented module `scales/price.py` that imports its neighbour gives a price
test: V1 `other_vendor` through a real process: an invented adapter `scales/adapter.py` answers `{"result": ...}`: 0, the part written; it exits 7: 4; key null: 2; its file absent: 2; in both no scratch folder and no verdict

| Edge of the brief | Outcome, exit | Test |
| --- | --- | --- |
| file lists identical | section 7 | DoD, both |
| `refs.py` outside with nothing; with a record; with a first card; at home | table 3.1 | S1, S2 |
| registry of a record named | red, 1 | S3 |
| no Go root | refused by name, 2 | M1 |
| no measuring folder, module or rates | tokens, one text, 0 | B1 |
| adapter null or absent | refused, 2 | V1 |
| twin deleted at HEAD | red, 1 | S5 |
| key absent, null, wrong type, file unreadable | 2 with the key; `band.py` 0 | S6 |
| tool that needs no key | `legacy`, `line_ref_tokens`, `rule_cuts.py` without the line, `--help`, imports of `band` | S4, M1; `legacy`: the row of `test_refs.py` with the data file taken away |
| `band.py` as a status line | 0 on every row | S6 |
| ties rows leave | section 9 | DoD |
| real measuring modules | section 8.1 | trace |

Battery `record-file`: S6 runs three rows of this table (absent file, wrong type, unknown extra key), card A for its tools, card B for the other three; the rest is held by `test_project.py::test_load_battery`. The reader is `project.py::load`; its whole table stands in `test_project.py`. One key per tool: `forge_home` and `code` for `refs.py`, `code` for `rule_cuts.py` and `mutate_once.py`, `price_module` for `band.py`, `other_vendor_adapter` for `other_vendor.py`.

| Battery row | `refs`, `rule_cuts`, `mutate_once`, `other_vendor` | `band` |
| --- | --- | --- |
| absent file | 2, the file's name; `rule_cuts`: `absent at HEAD` | 0, the text |
| empty file | 2, `empty` | 0, the text |
| a key absent | 2, `key <k>: missing` | 0, the text |
| a key null | `forge_home`, `code`: 2, `null is not legal`; the adapter: V1 | B1 |
| wrong type (a number) | 2, `key <k>` | 0, the text |
| a very large file | 2, `over 262144 bytes` | 0, the text |
| a duplicate key | 2, `stands twice` | 0, the text |
| an unknown extra key | judged as usual, one line | 0, the line on stderr, stdout one JSON line |
| a value out of range | an unknown word in `uses`; a path that leaves the repository: 2 | 0, the text |
| a new key through an existing reader | not applicable: N3 adds no key | the same |
| a row a new release no longer permits | the row "out of range": a dropped word is an unknown word | not applicable: a path has no list of legal values |

`refs.json` and `rule-cuts.json` are read by `project.rows`, whose outcomes `test_project.py` holds; here only S5 and the existing rows "broken `refs.json`" and `test_config`. The word registries go through `words.read_halves` (N6's battery): S3 holds this tool's outcome. No missed row was found for `forge/batteries.json`.

### 8.1 Existing tests and what each opens

| File | Opens today, by reading | Change |
| --- | --- | --- |
| `test_refs.py` | own trees; the stub `worklist.py` as a process | `world` adds `data_file()`; `PLAN = refs.words.PLAN`; `C:/QAFactory` becomes `C:/Bakery`, `fr:A14` becomes `kt:A14` |
| `test_rule_cuts.py` | **the real `forge/rule-cuts.json`** at import; own trees | an invented `CFG` with the general pages the rows use, `bakery/RULES.md` last, `not_confirming: ["W-188"]`; `CFG_TEXT = json.dumps(CFG)`; the ids `FR-<n>` become `KT-<n>`, `fr:` becomes `kt:`; `factory/cmd/factory/main.go` and `measure/tools/x.py` become `bakery/cmd/main.go` and `scales/tools/x.py`; commit 1 of `repo` gains `data_file()`; `test_config` keeps `keep=0` and `[]` on `config_of(doc)`, its two broken texts go to S5 as HEAD contents |
| `test_mutate_once.py` | own trees; the tool's file | `import mutate_once` after the tools folder is put on `sys.path`; both trees gain `data_file()` before their commit; `factory` becomes `bakery` |
| `test_band.py` | **the real `price.py`** at import; in `test_missing_root...`, once `main` reads keys, **the real `project.json`** | an invented module object with `bucket` and `compute` in the file, passed in `Prices`; the rows that only count tokens pass `Prices(None, None, None, "x")`; `band.ROOT` is patched to an own tree before `main`; `test_prefix_is_never_a_rate`, `test_price_is_the_one_source` and the rows "bad rate row" and "mixed currency" move to `test_home.py` with the real module |
| `test_other_vendor.py` | **the real `codex_arm.py`** through `ADAPTER`; the general fixture `fake_codex.py` | `World` patches `ov.ROOT` to its own folder with `data_file(other_vendor_adapter="scales/adapter.py")` and that file; `ov.ADAPTER` becomes `ov.adapter`; `test_real_sessions` moves to `test_home.py` |
| `test_carry.py` (project) | own trees | `world` and the late fixture add `data_file()`; one row: `late --since` a commit with no data file is judged |
| `test_home.py` (project) | the real files | gains the moved rows. The two files are imported as modules (`import test_band`, `import test_other_vendor`), never name by name: `world`, `git` and `put` are taken here. Fixtures by assignment, as the file does: `vendor, template = test_other_vendor.world, test_other_vendor.template`; the moved test is `test_real_sessions(vendor, capfd)`. `WRAP` and the import of `FAKE, wrap` move with it; the folder is that of `ov.adapter(ov.ROOT)[2]`. The rows "bad rate row" and "mixed currency" become `test_band_bad_rate_row_and_mixed_currency`. Card A: `test_code_root_lists` (the literal lists of section 2) and `test_rule_cuts_root_table`: `config_of` takes the real joined table, and `in_set` holds for `forge/calibration.md` and `forge/siblings.md` (W-376: with an invented `CFG` the two rows of `test_kept` no longer guard the real list). Card B: `test_band_and_adapter_of_this_project`: `band.prices(ROOT)` loads a module, `ov.adapter(ov.ROOT)` ends in `codex_arm.py` |
| `test_log_signature.py` | copies the general `rule-cuts.json` | unchanged: its log holds no `rule-to-code:` line, so no key is read (`estimate, not verified`; in the DoD) |
| `test_ratchets_root.py`, `test_dispatch_paths.py`, `test_worklist.py`, `test_hooks.py` | names of the tools, or the foreign-folder refusal, which comes before any key | unchanged |

The builder traces this once by the audit hook of N13's review (an open under the root is printed beside the test's name): no general test of the node opens a path of `project_files`.

## 9. Ties baseline

These 17 rows leave: `band.py::measure`; `mutate_once.py::factory`, `::measure`; `other_vendor.py::measure`; `refs.py::factory`, `::measure`; `rule_cuts.py::factory`, `::measure`; `test_band.py::measure`; `test_mutate_once.py::factory`; `test_refs.py::factory`, `::qafactory`, `::forge-2`, `::old-forge`; `test_rule_cuts.py::factory`, `::measure`, `::old-forge`. The other seven of the Lead's 24 are other nodes': five of `forge/refs.json` (N8), two of `forge/mods/cost-band` (N15).
Last step of each card: `python -B forge/tools/ties.py --update`. A row that stays means a name is still in the file: remove the name. No `ratchet-raise:` line is owed.

## 10. Functions taken from other nodes

| From | Function |
| --- | --- |
| N1, in main | `project.read(root, keys, rev=None, out=print)`, `project.rows(root, table, rev=None)`, `project.covers(patterns, rel)`, `ties.GENERAL` |
| N2, draft under review | `project.paths(code, *words)`; `ratchets.settings(root, keys, out=print)`; `ratchets.table(root, rel, rev=None, out=print)`; `helpers.CODE`, `helpers.data_file(**changes)` |
| N6, read in its worktree | `words.read_halves(root)` -> `(Halves(own, forge), error)`; `words.read_half(root, rel)` -> `(records, error)`; `words.REG`, `words.FORGE_REG`; `words.line_refs`, `words.twin_note` unchanged |
| N5 | nothing: `dispatch.py` holds one comment on `refs.py`; N5 goes first only because of `test_home.py` and `ties.json` |

If a name or signature changed when N2 or N6 landed, the builder takes the landed form and says so. A changed behaviour goes back to the Lead.

## 11. The builder's cards

Two cards, one after the other; both write `test_project_tools.py`, `test_home.py` and `ties.json`.

**Card A: refs and rule cuts.** After N2, N5, N6. Owns: `forge/tools/{refs,rule_cuts,carry}.py` (of `carry.py` the two places of 3.3), `forge/tests/{test_refs,test_rule_cuts,test_carry,test_project_tools,test_home}.py`, `forge/baselines/ties.json`.
Commits: 1) `refs.py`, `carry.py`, their tests and `test_code_root_lists`; 2) `rule_cuts.py` with its tests; 3) S1-S7; 4) the baseline.
DoD:
- `python -B -m pytest forge/tests/test_refs.py -q -p no:cacheprovider`, the same for `test_rule_cuts.py`, `test_project_tools.py`, `test_log_signature.py` (but for `test_refs.py::test_absolute_in_repo_carrier_absent_at_both_names_both`, red here before the change: a backslash in the temporary path); `python -B -m pytest forge/tests/test_carry.py -k "late or world or status" -q -p no:cacheprovider`; `python -B -m pytest forge/tests/test_home.py -k root -q -p no:cacheprovider`: green
- section 7, the rows of `refs` and `rule_cuts`: both outputs compared, in the hand-back
- exit 0: `refs.py check --base <B>`, `rule_cuts.py --base <B>`, `carry.py` with its CI arguments, `project.py check`, `ties.py --home`, `size_ratchet.py`, `lint_ratchet.py`, `clone_ratchet.py`, `suppress_ratchet.py`; `vulture_ratchet.py` shows no new name
- Grep with a positive control: `CODE_DIRS` and `rule_cuts.CODE` stand nowhere under `forge/tools`, `forge/tests`, `measure`

**Card B: the probe, the band, the other vendor.** After A. Owns: `forge/tools/{mutate_once,band,other_vendor}.py`, `forge/tests/{test_mutate_once,test_band,test_other_vendor,test_project_tools,test_home}.py`, `forge/baselines/ties.json`.
Commits: 1) `mutate_once.py`; 2) `band.py`; 3) `other_vendor.py`, each with its tests; 4) M1, B1, V1, S6; 5) the baseline.
DoD:
- `python -B -m pytest forge/tests/test_mutate_once.py -q -p no:cacheprovider`, the same for `test_band.py`, `test_other_vendor.py`, `test_project_tools.py`; `python -B -m pytest forge/tests/test_home.py -k "band or price or prefix or session or adapter" -q -p no:cacheprovider`: green
- `python -B -c "import sys; sys.path.insert(0,'forge/tools'); import archive, memory, trail, retro"` and `python -B measure/tools/calibration.py --help`: exit 0, since `band` no longer puts `measure/tools` on the path
- section 7, the rows of the three tools; `band.py` timed over 10 runs on each side, medians in the hand-back
- one real probe of a `.py` file by `mutate_once.py` in a clean tree of `H`, outcome `killed`
- the ratchets, `ties.py --home` and `refs.py check` of card A: exit 0

CI only, both: `tests`, `crap`, `vulture`. The full set is not run on this machine.

**Estimates**, nonblank lines written, `estimate` (command: `git diff --numstat <B>..<H>`):

| | Code | Tests, new | Tests, changed in place | Moved |
| --- | --- | --- | --- | --- |
| Card A | 92, built by the plan review | 65 | 25 | 0 |
| Card B | 86, built by the plan review | 45 | 40 | 65 |

Data: the shrinking baseline only. Test rows are written top-down until they reach the code lines; a row left out is named in the report. Lines moved between test files are not new test lines (the ruling for N13 and N2).

## 12. Otherwise

| Choice | A case it does not name |
| --- | --- |
| `forge_home`, headings, records | the table of 3.1 is complete: two values each |
| words of `uses` | an unknown word is a fault of `code`; the readers stop, the file is kept |
| suffix of the probe's target | not `.go`: judged as Python, whose message names what is legal, as today |
| form of the price module | anything that does not load or lacks the two functions: tokens and the reason |
| an exception inside a loaded module other than `ratchets.Refuse` | a traceback and exit 1, as today; the pane shows its last line |
| form of the adapter | a program that is no Python file fails in its process: exit 4 with the reason |
| data file at the base or at HEAD | absent at HEAD is refused; the base's `code` is never read |

## 13. Readers

The Lead's file, live names only; the blind spots by Grep of the module names, `CODE_DIRS`, `PY_DIRS`, `ADAPTER`, `built_of(` over `forge/{tools,hooks,board,tests,mods}`, `measure/{tools,tests,free-path,mybooks}`, `.claude`, `forge/*.md`, `forge/mechanisms.json`: 24 lines of imports and attributes, 3 of `built_of`.

| Reader | Answer |
| --- | --- |
| `carry.py`, `test_carry.py` | changed (3.3); its other calls keep their form; its own read of `rule-cuts.json` is N8's |
| `words.py` (`pinned_sources`, `line_ref_tokens`), `worklist.py` (`line_ref_tokens`), `ratchets.py`, `dispatch.py` (comments) | unchanged |
| `retro.py`, `archive.py`, `memory.py`, `trail.py`, `measure/tools/calibration.py` | unchanged: `transcripts`, `config_base`; the last three tools and `archive.py` are not in the Lead's list |
| `budget.py`, `usage_line.py`, `secret_scan.py`, `test_hooks.py` | unchanged: names in text |
| `forge/mods/cost-band/hooks/register.js` | unchanged: it reads the last line of stdout and the field `no_rates`; `plugin.json`, `marketplace.json`: N15 |
| `test_budgets.py::test_code_root_lists` | N2 moves it to `test_home.py`; changed there |
| `test_dispatch_paths.py`, `test_ratchets_root.py`, `test_worklist.py` | unchanged (8.1) |
| `ci-jobs.json`, `mechanisms.json` | unchanged: commands and texts keep their words; the constants stand in no row |
| `refs.json` | unchanged here; N8 (section 14) |
| `rule-origins.md`, `calibration.md`, `CLAUDE.md`, `builder.md`, the skills `boot-diet` and `other-vendor` | unchanged: commands stay. `critic.md` says how `--package` is given for Go: N10 reads that line |
| `suppress.json`, `ties.json`, `worklist-rows.yaml` | the first and the last unchanged; `ties.json` shrinks |

## 14. Forks, small choices, notes

The draft is written to (a) in both.

- **F1. Does the product's own code owe a card line outside the home?** Q2 (a) frees only the general files. `refs.json` judges `**/*.py`, `**/*.ts`, `**/*.go` over the whole repository, so a project with existing code would be red on each of its files from its first card. (a) Outside the home only files under a `code` row with the word `refs` owe the line -- recommended: the project says what its cards cover, and a starter with `code: []` begins green, with a note. (b) Every file that is not general owes it, the letter of Q2: strict, and red at once in a project that brings code. (c) No file owes it outside the home: the card line stops being a rule there.
- **F2. The exit code of `other_vendor.py` with a null or absent adapter.** The frame's sentence in 3.1 ("says so and exits 0") was written for checks. (a) Exit 2 -- recommended: exit 0 of this tool means a written review. (b) Exit 0 by the letter: a caller must read the text to see that nothing ran.

Ruled by the Lead, 28.12.2026, the owner away, until the Architect's check: F1 (a), which narrows the letter of Q2 (a) to the `code` rows with the word `refs`; F2 (a), an exception to the last sentence of the frame's 3.1, since this tool's exit 0 means a written review.

Small choices closed:
- "Record" in the empty state counts a work-list record and an owner word: either shows the project has begun.
- An empty project prints `not judged` and no `green`.
- `rule_cuts.py` reads `code` only for a log with `rule-to-code:`.
- The probe reads the review tree's data file; a tree from before N1 is refused by name.
- `band.py` loads the module by its path and enters it in `sys.modules` under the name `project_price_module`, so no other `import price` is touched.

Notes for other nodes:
- N8: `allow` rows whose token is a card id or `card line` (`rule_cuts.py::B22`, `test_rule_cuts.py::B22`, the `measure/` rows) and those of `forge/worklist.yaml` go to the twin of `refs.json`. Left in the general half, they are red as `stale` in every other project, where those findings do not exist. `W-188` of `not_confirming` goes to the twin of `rule-cuts.json`.
- N7: its scratch project runs `refs.py check` empty, after a first record and after a first card. Every red line there is a shipped text that names a file of this repository: a finding for N9 to N12.
- N14: with the key `plan_page`, the note on plan keys in `refs.py` follows the key instead of `forge_home`.
- N10: the skill `other-vendor` says what a project without an adapter does.

## 15. Reading trail

- Whole: both frame parts, the readers file, the drafts of N2 and N6, `project.json`, `project.py`, the five tools, `refs.json`, `rule-cuts.json`, the five test files of the tools, `helpers.py`, `codex_stand.py`.
- In part: `words.py` of N6's worktree (constants, the registry readers, carriers, `general`), `carry.py` (`Rules`, `built_of`, `late_view`, `late_since`), `ratchets.py` (`base_doc`, `read_json`, `root_of`, `guarded`, `text_file`), the head of `ties.py`, `test_project.py::GOOD`.
- By Grep: `ties.json` (17 rows), `price.py` (functions, imports), `register.js` (its reading of the output), `test_home.py` (names), the draft of N5 (its lines on these tools), `test_carry.py`, `test_budgets.py`, `test_log_signature.py`, `mechanisms.json` (constants only).
- Measured: `factory/hooks/**` holds no file (Glob; control: other folders of the brief's Glob calls gave files); eight `- owns` lines with `factory/hooks`, five beside another code path; no card heading in the other three files.
- Read in part after the draft was written, at the token warning ([private] of 250,000): `carry.py::late_since`; the rest was not re-read against the code.
- Not read: the bodies of the late tests in `test_carry.py`, `calibration.py` beyond its import, the text of the five tools' rows in `mechanisms.json`.
- From knowledge, `estimate, not verified`: `git diff` with an empty path list prints every file; the id of git's empty tree works with no object stored; `spec_from_file_location` gives `None` for a file that is not `.py`.

similar: an empty list handed to a tool as "no filter" (`git diff --`) is the same trap for any list from `code`; a test that patches a module global (`band.price`, `ov.ADAPTER`) hides which real file it opens; an older tree judged by today's keys (`carry late --since`) is a sibling of N2's `rows_at`.
friction: `carry.py` calls `card_states` on an unpacked older tree, and four importers of `band.py` are not in the readers file: it lists files that name the path, not modules that import it.
