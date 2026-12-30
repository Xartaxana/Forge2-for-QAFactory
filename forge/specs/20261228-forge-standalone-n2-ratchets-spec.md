# N2: the ratchets and ci.py read the project's rows (L-705ZSB, t-11263ZSB)

designer: this file; fix round by the Lead, 28.12.2026, after the plan review `reviews/20261228-forge-standalone-n2-ratchets-review.md` (findings 1-9)
Frame: `20261227-forge-standalone-phase1-frame-spec.md` (part 1: section 7) and its part 2 (3, 3.1, 3.2, 5, 6, Notes). Drafts built on: N1 (`...-n1-data-file-spec.md`), N13 (`...-n13-tests-spec.md`). None is reopened.
Память: рэтчеты читают корни кода из файла данных проекта; токен tests / ratchets read code roots from the project data file; uses capability; tests token -- ничего по теме (a miss is no proof); the search returned only D-81LOQ and L-543LOQ, about another token
manifest-skip: factory answers (`project differs:`, `free agent:`) -- the node touches no file under `factory/`

The designer had no shell. A claim about what a command prints is marked `estimate, not verified` or stands in the DoD as a command to run.

## 1. Scope, invariants, variety

After N2 none of the eight tools names this project. Seven ratchets and `ci.py` take folders from the key `code`, `size_ratchet.py` takes its counted files from `counted_rows`, and the `tests` command carries `{tests}`. What each tool judges here stays the same.

variety: none -- the factory's package does not change (frame, section 1). Invariants of `factory/RULES.md`: none touched.
Invariants of the frame: I2 by section 7; I3 because no function has a default list of folders; I4 by one reader (`project.read`), one function from rows to paths (`project.paths`), one from paths to globs (`ratchets.suffixed`, `ratchets.globs`).

**Reading of a non-goal.** The brief leaves "the join of split tables" to N8, and also marks two edges on joined tables as N2's. This draft reads it so: N8 moves the rows into twins; N2 turns its own tools' reads to `project.rows`, which joins. Until N8 no twin exists and `rows` returns the general file as it is.

| Check altered | Owner served | Class |
| --- | --- | --- |
| scope of lint, clone, crap, vulture, suppress, size | data (code) | shape |
| a product suppression needs a person's word (now "under `product_root`") | intent (the person) | safety |
| a budget row may name a word of `uses` | data (code) | xref |
| `narrowed:` lines of `size_ratchet.py` (fork F2) | data (code); whether it is right is the critic's | presence, never a verdict |

Direction of error: a missing row makes a tool judge less, so silence is the danger. It is answered by the basis (crap, vulture, suppress), by the `not judged:` line and by the `narrowed:` lines. No function takes a more consequential role.

## 2. Final `uses` words

The words of N1 stand; none is added, none changes meaning, and `project.json` does not change. Order was checked by reading the rows against each constant.

| Tool | Paths, in this order | Equals today's constant |
| --- | --- | --- |
| clone, crap | `ratchet` | `ROOTS`: same five, same order |
| lint | `ratchet`, then `tests` | `ROOTS + EXTRA`: same seven, same order |
| vulture | `dead-code` | its `ROOTS`: same four, same order |
| suppress | `suppress` as `<p>/**/*.py`; the git hooks' glob; `suppress-go` as `<p>/**/*.go` | `SCOPE`: same five strings, same order, so the basis is equal |
| `ci.py` token `{tests}` | `tests` | the two literal paths, same order |

`size_ratchet.py`:

| Part | From | Difference in strings, and why the files are the same |
| --- | --- | --- |
| mechanism files | constants of every project, plus for each `mechanism` path: the path itself, `<p>/*.py`, `<p>/*.yaml` | gone: `factory/hooks/*.py` (no such folder). New: `*.yaml` under the tool and hook folders, `*.py` under `factory/data`: Glob finds no such file |
| Go packages | `go` | gone: `factory/hooks/` (no such folder) |
| counted rows | each row of `counted_rows`: ids `<prefix>:<id>` | same two files, same prefixes |
| product lines | `product-lines` as `*.py`, the git hooks' glob, `go` as `*.go` | gone: `factory/hooks` |
| test lines | `test-lines` as `*.py`, `go` as `*_test.go` | gone: `factory/tests` (no such folder). Today Go tests are taken from the whole of `factory/`; Glob `factory/**/*.go` lists only files under `factory/tools` and `factory/cmd` |

**One named difference:** the glob `forge/project/*.json`, asked for by the frame, adds the item `forge/project/project.json`. Its row stands complete in `forge/mechanisms.json`, so nothing is owed and its `ignored:` line goes.

## 3. Constants of the eight tools

| Constant | Replaced by |
| --- | --- |
| `ratchets.ROOTS` | `code`, word `ratchet` (a bridge stays until N5: fork F1) |
| `lint_ratchet.EXTRA` | `code`, word `tests` |
| `vulture_ratchet.ROOTS` | `code`, word `dead-code` |
| `suppress_ratchet.SCOPE` | `code`, words `suppress`, `suppress-go`; `forge/hooks/git/*` becomes `ratchets.GIT_HOOKS` |
| `"factory/"` in `suppress_ratchet` (three conditions, one message) | `product_root` |
| `size_ratchet.MECH` | `FORGE_MECH` (the globs of every project) plus `code`, word `mechanism` (bridge: fork F1) |
| `size_ratchet.GATES`, `VIEWS` | `counted_rows` |
| `size_ratchet.TESTS`, `PRODUCT`, `GO_ROOTS`, the two globs inside `figure` | `code`, words `test-lines`, `product-lines`, `go` |
| `clone_ratchet`, `crap_ratchet` | they hold no path of their own, only `ratchets.ROOTS` |
| the literal paths in the row `tests` | the token `{tests}` |
| `ci.SETUP`, `ci.LIST_REL`, `size.REL`, `size.ROWS`, `BINARY_SUFFIXES`, `GO_MARKERS`, the list files' `rel` | stay: they name the forge or a supported environment, not the project |

## 4. Code

### 4.1 `forge/tools/project.py` (one function, one fix)

```python
def paths(code, *words):
    """The paths of the code rows that have one of the words: word by word, each in the order written, once."""
    return list(dict.fromkeys(row["path"] for word in words for row in code if word in row["uses"]))
```

It stands here, not in `ratchets.py`, because `ci.py` needs it and `ratchets.py` imports `ci.py`.

**The fix.** `rows` returns `None` for "the commit holds no table", but also for a general half that is the JSON `null`, so a broken table would read as "born". After the `ABSENT` check a general half that is `None` raises `Broken("%s: null is no table" % table)`. Today `size_ratchet.gaps` refuses such a file with exit 2 (`test_budgets.py`, row "file null").

### 4.2 `forge/tools/ratchets.py`

`import project` at the top (it imports none of the forge's modules).

```python
GIT_HOOKS = "forge/hooks/git/*"  # hook files have no extension, so no *.py glob finds them


def settings(root, keys, out=print):
    """The project's values of these keys; a fault of one of them is this tool's refusal, exit 2."""
    try:
        return project.read(root, keys, out=out)
    except project.Broken as exc:
        raise Refuse(str(exc))


def table(root, rel, rev=None, out=print):
    """A split table with both halves joined, in the tree or at rev; None, with the `born` line, when rev holds none."""
    try:
        doc = project.rows(root, rel, rev)
    except project.Broken as exc:
        raise Refuse("%s%s" % (rev[:12] + ":" if rev else "", exc))
    if doc is None:
        out("born: %s holds no %s, raises not judged" % (rev[:12], rel))
    return doc


def plain(path):
    return path.replace("[", "[[]")  # a bracket in a folder's name is an ordinary character, as in project.covers


def suffixed(paths, suffix):
    """`<path>/**/*<suffix>` for a folder; a path that is itself such a file stands alone."""
    return [plain(p) if p.endswith(suffix) else "%s/**/*%s" % (plain(p), suffix) for p in paths]


def git_hooks(paths):
    """The git hooks' glob, when one of the paths holds them."""
    return [GIT_HOOKS] if any(GIT_HOOKS.startswith(p + "/") for p in paths) else []
```

- `globs(roots)` gives for each root the root itself and `<root>/**` (through `plain`), so a row that names one Python file is judged, not passed over. `files_of` drops folders, so today's lists do not change.
- `Spec.__init__` gains `uses=()`, `keys=()`, `shape=None` and sets `values = {}`, `roots = []`. New method:

```python
    def load(self, root, out=print):
        """Fill roots and scope from the key `code`; a tool with no `uses` needs no key and reads no file."""
        if self.uses:
            self.values = settings(root, ("code",) + self.keys, out)
            self.roots = project.paths(self.values["code"], *self.uses)
            self.scope = self.shape(self.values["code"]) if self.shape else globs(self.roots)
```

- `drive`: after `check_args` (a missing library or an unreadable named input keeps its own message) and before `--basis`: `mod.SPEC.load(a.root)`. After the `--basis` branch, when `uses` is set and `roots` is empty, print `not judged: no code row with the word <words joined by " or ">` and **go on**. The scan of no files is green; a baseline is still compared, so a list emptied in `project.json` is refused by `check_basis`, and a baseline deleted in the same change is still red as a raise.
- `basis()` keeps taking no argument: `universality.py` and `ties.py` use the same driver, name no `uses`, and do not change.
- `ROOTS` goes; bridge at the end of the module (fork F1):

```python
def _late(name):  # dispatch.py reads ROOTS until node N5 gives it the key; this repository's own rows, as the constant was
    if name == "ROOTS":
        return tuple(project.paths(settings(ROOT, ("code",), str)["code"], "ratchet"))
    raise AttributeError(name)


__getattr__ = _late  # a variable: vulture skips a special name there, not on a module-level def
```

### 4.3 The list tools

| Tool | Change |
| --- | --- |
| `lint_ratchet.py` | `SPEC = Spec("forge/baselines/lint.json", uses=("ratchet", "tests"))`; `basis` and `scan` take `SPEC.roots`; `EXTRA` goes; the docstring says "the code rows with the word ratchet, and those with the word tests (F256 (b))" |
| `clone_ratchet.py` | `uses=("ratchet",)`; `SPEC.roots` in `basis`, `scan` |
| `crap_ratchet.py` | the same; `write_rc` begins with `SPEC.load(root, str)`, because the CI feed calls it with no `main`, and takes its folders by the block below; the rest in 4.5 |
| `vulture_ratchet.py` | `uses=("dead-code",)`; `ROOTS` goes |
| `suppress_ratchet.py` | below |

`crap_ratchet.py::write_rc`:

```python
    folders = dict.fromkeys(r if os.path.isdir(os.path.join(root, r)) else os.path.dirname(r) or "." for r in SPEC.roots
                            if os.path.exists(os.path.join(root, r)))  # coverage takes folders, so a file's row gives its folder
    roots = "".join("    %s\n" % f for f in folders)
```

`suppress_ratchet.py`:

```python
def patterns(code):
    python = project.paths(code, "suppress")
    return ratchets.suffixed(python, ".py") + ratchets.git_hooks(python) + ratchets.suffixed(project.paths(code, "suppress-go"), ".go")


SPEC = ratchets.Spec("forge/baselines/suppress.json", uses=("suppress", "suppress-go"), keys=("product_root",), shape=patterns)


def of_product(mod, identity):
    """Whether a finding stands under the product's folder; never, for a tool that does not read product_root or a null one."""
    product = mod.SPEC.values.get("product_root")
    return bool(product) and identity.startswith(ratchets.encode(product) + "/")
```

- `basis()` gives `list(SPEC.scope)` as `roots`; `scan` reads `SPEC.scope`.
- The three conditions `startswith("factory/")` become `of_product(...)`. For `ties` and `vulture`, which share `update_with_record`, it is false; no file they judge lies under `factory/`, so nothing changes.
- The message becomes `product suppression needs a person's word: --update --record W-<n>`; the first docstring line drops "factory".
- `update_with_record`: `mod.SPEC.load(args.root)` right after `args.root = ...`. For `ties`, which has no `uses`, that does nothing.

### 4.4 `forge/tools/size_ratchet.py`

```python
DATA_KEYS = ("code", "counted_rows")  # KEYS stays the six answers of a mechanism row
WORDS = ("mechanism", "go", "product-lines", "test-lines")
FORGE_MECH = ("forge/hooks/git/*", "forge/tools/*.sh", "forge/hooks/*.json", "forge/*.json", "forge/*.yaml",
              "forge/models/*/joint.json", "forge/project/*.json")  # what every project holds; L-677NVY: the joint file


def mech_globs(code):
    """FORGE_MECH, and for each `mechanism` path the path itself (a file) and its *.py and *.yaml, one level deep."""
    return list(FORGE_MECH) + [g for p in map(ratchets.plain, project.paths(code, "mechanism")) for g in (p, p + "/*.py", p + "/*.yaml")]


def rows_at(root, rev, out=str):
    """The project's rows at rev; the working tree's, said through out, when rev holds none that can be read."""
    try:
        found, why = project.read(root, DATA_KEYS, rev, str), "%s holds no %s" % (rev[:12], project.REL)
    except project.Broken as exc:
        found, why = None, str(exc)
    if found is None:
        out("%s; the rows of the working tree are taken" % why)
    return found or ratchets.settings(root, DATA_KEYS, str)
```

- **Why the fallback.** At a base from before N1 every known gap would otherwise look new, and a broken file in the base commit would block the branch that repairs it. The tree's own fault is still exit 2.
- `items(root, rev, out)`: rows from `rows_at(root, rev)`; files by `mech_globs`; Go folders by `go`; ids of `forge/ci-jobs.json` from `ratchets.table(root, rel, rev, str)`; ids of each `counted_rows` row from `base_doc`, as today. `ids` takes the document in place of `root, rev`.
- `gaps`: `ROWS` through `ratchets.table(root, ROWS, rev, born.append)`.
- `run`, in order: `now = ratchets.settings(a.root, DATA_KEYS)`; budgets by `ratchets.table(a.root, REL)` and `check_rows`; one line `not judged: no code row with the word <words>` for the words with no path, joined by ", "; base; `old` by `ratchets.table(a.root, REL, base)`, or `base_doc(a.root, None, ...)` when there is no base, for its line.
- **A budget row with `uses`** (frame 3.2; N8 writes the first one). `check_rows` takes exactly one of `paths` and `uses`; `uses` is one word of `project.USES`, legal with the unit `nonblank_lines` only. After `check_rows`, `resolved(rows, code)` (below) gives such a row its globs: the current rows with the tree's `code`, the old ones with `rows_at(root, base, print)`. `measure` and `raised` stay as they are, so a narrowed `code` reads as "scan narrowed" and a base with literal `paths` is read as it stands.
- `figure(root, code)`: the globs of section 2.
- The `not judged:` line of `run` is printed after `check_rows` and covers `WORDS` and the words of the budget rows.
- Fork F2 (a): with a base, print `narrowed: code <path> lost the word <word>` and `narrowed: counted_rows lost <path>` for what the base's rows hold and the tree's do not; never a verdict.
- `glob`, `count_rows`, `kept`, `hooks`, `owed`, `raised` keep their bodies. Bridge `_late` and `__getattr__ = _late` for `MECH`, as in 4.2, giving `mech_globs(...)` (fork F1).

```python
def resolved(rows, code):
    """The rows; one with `uses` gets the globs of its word's paths: Go files for a Go word, Python files for any other."""
    out = {}
    for key, row in rows.items():
        if isinstance(row, dict) and "uses" in row:
            suffix = ".go" if row["uses"] in ("go", "mutate-go", "suppress-go") else ".py"
            row = dict(row, paths=ratchets.suffixed(project.paths(code, row["uses"]), suffix))
        out[key] = row
    return out
```

For N8: `forge_code` resolves to the four literal globs of today in the same order (read, not run), so its change to `uses` prints no "scan narrowed" and the raise line the frame plans for that row is not needed.

### 4.5 `forge/tools/ci.py` and the `tests` command

`project` is imported inside the two functions that need it: `ci.py` still loads where it stands alone.

```python
TESTS = "{tests}"
BARE = re.compile(r"[\w./-]+")  # a path that a shell takes as one word


def jobs(root=None, rev=None):
    """The one job list, both halves joined and judged, in the tree or at a commit; None when the commit holds none."""
    import project
    at = rev + ":" if rev else ""
    try:
        rows = project.rows(root or ROOT, LIST_REL, rev)
    except project.Broken as exc:
        raise Refuse(at + str(exc))
    return None if rows is None else judge_rows(rows, at + LIST_REL)


def tests_value(root):
    """The paths of the code rows with the word tests, as words of a command; "" when no row has it."""
    import project
    try:
        found = project.paths(project.read(root, ("code",))["code"], "tests")
    except project.Broken as exc:
        raise Refuse(str(exc))
    for path in found:
        if set(path) & set('"$`%'):
            raise Refuse("%s: %s cannot stand in a command" % (project.REL, path))
    return " ".join(p if BARE.fullmatch(p) else '"%s"' % p for p in found)
```

- `parse_rows(text, where)` keeps the JSON step and calls `judge_rows(rows, where)`, its present body from `isinstance(rows, list)` on. `load(path)` stays: a file named by hand is read alone.
- `--list` has the default `None`: `rows = load(a.list_path) if a.list_path is not None else jobs()`.
- `check` reads the base by `jobs(ROOT, base)`; `None` prints today's `born:` line. The error text keeps the form `<sha>:forge/ci-jobs.json: ...`.
- `fill(cmd, base, head, root=None)`: when `TESTS` stands in `cmd`, `tests_value(root or ROOT)`; an empty value prints `no value for {tests}: no code row with the word tests` and returns `None`, which is exit 3 as for the other tokens.
- `commands(todo, feeds, base, head, here)` fills no row that `skipped_here(r, here)` names. So pre-push, where the row `tests` is not run, does not read the data file, and a broken file does not stop the other jobs. A run that includes the row stops with exit 2 and names the key.
- The feed needs nothing: `{module}` carries `{tests}` into `run`, and `fill` comes after `put`.
- The docstring names `{tests}`; the comment at `BASE_DOOR`, "imports the standard library alone", gains "(and `project.py`, late)".

`crap_ratchet.py`: `tests_command` takes `ci.jobs(root)` and `ci.fill(row["command"], None, None, root)` inside the present `try`; the `PYTEST` check stands before `fill`; a `None` from `fill` is `NotJudged("the tests row holds a token with no value")`, exit 3. `limit_of` reads `project.rows(root, rel)`, with `Broken` turned into `Refuse("crap_limit: ...")`.

`forge/ci-jobs.json`, row `tests`: `python -B -m pytest {tests} -q -p no:cacheprovider -n auto --dist loadfile`. No other row changes.

`forge/mechanisms.json`, texts only: the row `ci:tests` quotes the new command; the row of `lint_ratchet.py` says "the folders of tests" in place of the two paths. The builder searches the file for `measure/tests` and `ROOTS`, and changes only rows of this node's tools.

## 5. Edges

A, B: the builder's card (section 9). "K", "N", "T", "J", "U", "P": the test of section 6.

| Edge | Outcome | Test |
| --- | --- | --- |
| lists identical before and after | section 7 | DoD, both |
| basis of each baseline unchanged | `--basis` equal; no raise line | DoD A |
| narrowed `code`, with a baseline | exit 2, `basis roots ... -> ...` and the door | N |
| narrowed `code`, no baseline (lint, clone; the words of size and ci) | `narrowed:` line of size (F2); `not judged:` when nothing is left | N, U |
| all rows gone and the baseline deleted in one change | red: `clear`, `basis` | N |
| key absent, null, wrong type; file unreadable | exit 2 naming the key, in each tool that reads it | K |
| tool that needs no key | `universality`, `project.py`, `ci.py matrix`, `check` and `--local` do not load the data file | T (`--local` row); `test_universality.py` unchanged |
| no row with a word | list tools: `not judged:`, 0; size: the same line, the rest judged; `{tests}`: exit 3 | N, U, T |
| path of `code` that does not exist | judged as empty, stays in the basis; `project.py check` names it, red at home (N1); in `{tests}` pytest itself fails on it, red (`estimate, not verified`) | not applicable to a new row: N1's `test_check_lists_every_fault_and_lost_path` |
| a `code` path that is a file, holds a space or a bracket | judged; quoted in `{tests}` | N, T (the bracket: no row, cut for the volume) |
| another project | every fixture has the invented root `bakery` | all general rows |
| real file, one row per tool | the CI rows of the tools; the joints of `test_home.py` | section 6 |
| twin deleted at HEAD | `ci.py check`, `gaps`, `raised` red as for any lost row | J |
| general CI row fed by a project row | exit 2 by `check_source`: general rows come first | J |
| `product_root` null | no word needed, the suppression is an ordinary finding | P |
| base with no data file, or a broken one | the tree's rows, said | U |

Battery `record-file`: the reader is `project.py::load` (whole battery in `test_project.py`). For the keys `code` and `counted_rows`:

| Battery row | Here |
| --- | --- |
| absent file; key null; unknown extra key | K |
| every other row | `test_project.py::test_load_battery`, one reader |

The split tables are read by `project.rows`, whose outcomes are tested in `test_project.py`; N2 adds the row "general half `null`" there. The baselines go through `load_list`, unchanged: not applicable.

Otherwise:

| Choice | A case it does not name |
| --- | --- |
| words of `uses` | an unknown word is a fault of `code` (N1): the readers of `code` stop, the file is kept |
| kind of a `mechanism` path | a file is itself, a folder its `*.py` and `*.yaml`; another suffix is no item, as today |
| characters of a `tests` path | anything a shell would expand is refused by name, never passed on |
| token in a command | an unknown `{word}` stays as written, as today |
| state of the base | fallback to the tree's rows, said |

## 6. Tests

New file `forge/tests/test_code_key.py` (card line `L-705ZSB`), strongest first. `helpers.py` gains the invented rows `CODE` and `data_file(**changes)`, which returns `{"forge/project/project.json": <text>}` built from `test_project.GOOD` (imported inside the function: `conftest.py` loads `helpers` before pytest rewrites the test files).

`CODE`: `bakery` [ratchet, mutate-go]; `forge/tools`, `forge/hooks`, `forge/board`, `scales/tools` with the words the real file gives to `forge/tools`, `forge/hooks`, `forge/board`, `measure/tools`; `forge/tests`, `scales/tests` [tests, test-lines]; `bakery/tools` [mechanism, go, product-lines]; `bakery/cmd` [go]; `bakery/data` [mechanism]; `forge` [suppress]; `bakery` [suppress, suppress-go]. `counted_rows`: `bakery/data/gate-rules.yaml` gate, `bakery/data/dashboard.yaml` view.

Card A:
- test K: tool (crap, lint, clone, suppress, vulture) by three faults: no file and `code: null`, exit 2 with the cause; an unknown extra key, exit 0 with one line; plus `product_root` missing for suppress. `importorskip` for vulture. The other rows of the battery stand in `test_project.py::test_load_battery`.
- test N: against a baseline written with the full rows: one row dropped, then all rows dropped: exit 2 with `basis roots`; no baseline and no row: exit 0 with `not judged:`; the baseline deleted together with the rows, against its commit: exit 1; a row naming one file, in a folder with a space: its finding is printed.
- test P: a marker under `bakery/` is red without a word and green with one; with `product_root: null` it is an ordinary finding.

Card B:
- test T: `fill` with the invented rows gives `forge/tests scales/tests`; a path with a space is quoted; one with `$` is refused; no row is `None` and exit 3; a broken key exits 2 for a run with the row and 0 for `--local`, where the row is skipped.
- test J: one repository, general half and twin committed, twin deleted at HEAD: `ci.check` 1, `size.owed` 1, `size.raised` names the row; a general row fed by a row of the twin: exit 2.
- test U: a budget row with `uses` measures the word's folders; the word taken from one path is "scan narrowed" and a `narrowed:` line; a base with the literal globs gives no key; a base with no data file says so, and the data file's own row is the only one owed; a budget row with the word `go` over a Go file beyond its ceiling is red. K's three faults, and `counted_rows: null`, for `size_ratchet`.

Existing tests, by file, and what each opens:

| File | Opens | Change |
| --- | --- | --- |
| `test_ratchets.py` | own trees; the real `ci-jobs.json` and, once `write_rc` reads the key, the real `project.json` (`test_ci_real_feed`); the real tree (`test_roots_hold_board_and_scope_walks_it`); the real git repository for `HEAD` (`test_ci_base`) | the first two move to `test_home.py`; `world` adds `data_file()`; `test_coverage_child_in_a_subfolder`, which does not use `world`, puts `data_file()` too; `test_ci_real_feed` moves in A still calling `ci.load`, and B turns it to `ci.jobs()`; `factory` becomes `bakery`, `measure/tools` becomes `scales/tools`, two comments lose the old plan's file name |
| `test_quality_ratchets.py` | own trees; runs the real tool file | the fixture writes `data_file()`; `factory/` becomes `bakery/`; the message text of 4.3. `test_vulture_unavailable` needs no data file: the library is checked first |
| `test_budgets.py` | own trees; the general `TESTING.md` | card B: `budg` adds `data_file()`; `factory` becomes `bakery`; `figure(g, CODE)`, and in `test_go_packages` it prints `tests: 2 lines, product: 3 lines (ratio 0.67)`, since `other_test.go` stands in no `go` folder; the row "file null" expects `null is no table`; `test_code_root_lists` moves to `test_home.py` (card A). `put`, `run`, `world`, `REGF`, `clean_env` keep names and signatures: `test_universality.py` imports them |
| `test_ratchets_root.py` | runs the real tools from other folders | unchanged: its rows assert the foreign-folder refusal, which comes before any key |
| `test_log_signature.py` | own repository; copies the general `rule-cuts.json` | unchanged: `ci.check` keeps its signature |
| `test_hooks.py::_push68` | copies the real `ci.py` alone into its repository | one line (card B): copies `project.py` beside it, because the default list is now read through it |
| `test_dispatch_paths.py`, `test_dispatch_checks.py`, `test_token_tools.py` | through the bridge, the real `project.json` | unchanged; N5 frees them |
| `test_project.py` | own trees | one row: general half `null` |
| `test_ties.py`, `test_universality.py` | own trees | unchanged: their tools name no `uses` |
| `test_home.py` (project) | the real files | gains the two tests of `test_ratchets.py`, `test_code_root_lists`, and the reads below |
| `measure/tests/test_calibration.py` (project) | the real `project.json` | its last test takes `project.paths(project.read(ROOT, ("code",))["code"], "ratchet")` for `ratchets.ROOTS` |

A test that calls `basis()` before `main` first loads the invented rows. `test_ratchets.py` gets `def basis_of(mod)` (`test_list_rules` has a parameter `basis`): write `data_file()` into a temporary folder, `mod.SPEC.load(folder)`, return `mod.basis()`. The module-level `DRIFT` and the five calls use it; `test_quality_ratchets.py` imports it.

`test_code_root_lists` in `test_home.py` compares the real rows with the word `ratchet`, less `product_root`, against `rule_cuts.CODE` and `refs.CODE_DIRS` (N3 replaces those) and against the word `product-lines`.

**`test_home.py` and `forge/ci-jobs.json`: decided here, in N2.** Its four reads become `ci.jobs()`, the list the tool itself runs. Before N8 it equals the general file, after N8 the joined list, so N8 does not touch this file. The moved `test_ci_real_feed` reads `ci.jobs()` too.

Volume (`TESTING.md`, item 5): section 9. A row that does not fit is named in the report, never squeezed in.

## 7. Before and after

Run in one worktree, at the merge-base `B` and at the branch head `H`, from its root. The same command serves both sides. `diff` of the two outputs is empty except where the last column says otherwise.

| Tool | Command | May differ |
| --- | --- | --- |
| lint, clone, vulture, suppress | command L with the module's name | nothing in the lines `judged:` |
| crap | command L with `crap_ratchet`, `t.main(['--local'])` | the same |
| each of the five | `python -B forge/tools/<tool>.py --basis` | nothing |
| size, items | `python -B -c "import sys; sys.path.insert(0,'forge/tools'); import size_ratchet as s; print('\n'.join(sorted(s.items('.', 'HEAD'))))"` | one more line, `forge/project/project.json` |
| size, lines | command S | nothing in the sorted unique lines `read:`. In the tool's own text: `mechanisms` and answered items grow by one, one `ignored:` line goes; `forge_code` and the figure line move by the size of the diff |
| crap, source folders | `python -B -c "import sys,tempfile; sys.path.insert(0,'forge/tools'); import crap_ratchet as c; print(open(c.write_rc('.', tempfile.mkdtemp())).read())"` | the line `data_file` |
| crap, tests command | `python -B -c "import sys; sys.path.insert(0,'forge/tools'); import crap_ratchet as c; print(c.tests_command('.'))"` | nothing |
| ci, `{tests}` | at `H`: `python -B -c "import sys; sys.path.insert(0,'forge/tools'); import ci; print(ci.fill(ci.jobs()[0]['command'], None, None))"` | equals, byte for byte, the `command` of the row `tests` at `B` |

Command L (it prints the files the tool hands to its reader, through its own `main`):

```
python -B -c "import sys; sys.path.insert(0,'forge/tools'); import ratchets as r, lint_ratchet as t; k=r.parse_all; r.parse_all=lambda root,files,*a,**b:(print('\n'.join('judged: '+f for f in files)),k(root,files,*a,**b))[1]; sys.exit(t.main([]))"
```

Command S:

```
python -B -c "import sys; sys.path.insert(0,'forge/tools'); import ratchets as r, size_ratchet as t; k=r.files_of; r.files_of=lambda *a:(lambda f:(print('\n'.join('read: '+x for x in f)),f)[1])(k(*a)); sys.exit(t.main([]))"
```

Control: lint's list has 119 lines at `B`. At `H` it has one more, `forge/tests/test_code_key.py`, the only file list that grows; `suppress` and `size` gain the same file. The builder compares after removing that one path.

None of these commands was run by the designer (`estimate, not verified`).

## 8. Ties baseline

All 13 rows of the node's files leave: `ratchets.py` factory, measure; `lint_ratchet.py` measure (D-165ZSB); `size_ratchet.py` factory, measure; `suppress_ratchet.py` factory, measure; `vulture_ratchet.py` measure; `test_budgets.py` factory; `test_quality_ratchets.py` factory; `test_ratchets.py` factory, measure, forge-2. Card A drops nine: all but the two of `size_ratchet.py`, the one of `test_budgets.py` and, if a hit is left in the `ci.py` part of the file, `test_ratchets.py::forge-2`. Card B drops the rest.

Last step of each card, after its commits: `python -B forge/tools/ties.py --update`, with no record (rows only leave). A row that stays, or a new one, means a name is still in the file: remove the name. No `ratchet-raise:` line is owed by this node.

## 9. The builder's cards

Two cards, one after the other: `crap_ratchet.py`, `helpers.py`, `test_ratchets.py`, `test_budgets.py`, `test_home.py`, `test_code_key.py` and `ties.json` have both as writers.

**Card A: the list tools.** Owns: `forge/tools/{project,ratchets,lint_ratchet,clone_ratchet,crap_ratchet,vulture_ratchet,suppress_ratchet}.py`, `forge/tests/{helpers,test_code_key,test_ratchets,test_quality_ratchets,test_home,test_project,test_budgets}.py` (of the last only the moved test), `measure/tests/test_calibration.py`, `forge/baselines/ties.json`.
Commits: 1) `project.paths`, the `null` fix, `ratchets.py`, the five tools, and the tests they break, together (no commit with a tool that finds no root); 2) K, N, P; 3) the baseline.
DoD:
- `python -B -m pytest forge/tests/test_code_key.py -q -p no:cacheprovider`; `python -B -m pytest forge/tests/test_ratchets.py -k "crap or list_rules or driver or clone or lint or unreadable or clean or coverage or complexity" -q -p no:cacheprovider`; `python -B -m pytest forge/tests/test_quality_ratchets.py -q -p no:cacheprovider`; `python -B -m pytest forge/tests/test_home.py -k "roots_hold or code_root_lists" -q -p no:cacheprovider`; `python -B -m pytest measure/tests/test_calibration.py -k code_roots -q -p no:cacheprovider`: green
- `python -B -m pytest forge/tests/test_dispatch_paths.py -k mechanism -q -p no:cacheprovider` green: the bridge
- section 7 for the five tools: both outputs compared, in the hand-back
- exit 0: `project.py check`, `ties.py --home`, `lint_ratchet.py`, `clone_ratchet.py`, `suppress_ratchet.py`, `size_ratchet.py`; `vulture_ratchet.py` shows no new name; `crap_ratchet.py --local --list` shows no touched function above `crap_limit`

**Card B: size, ci, the token.** After A. Owns: `forge/tools/{size_ratchet,ci,crap_ratchet}.py`, `forge/ci-jobs.json`, `forge/mechanisms.json` (texts), `forge/tests/{helpers,test_code_key,test_budgets,test_ratchets,test_home,test_hooks}.py` (`test_hooks.py`: the one line of `_push68`), `forge/baselines/ties.json`.
Commits: 1) `size_ratchet.py` with `test_budgets.py`; 2) `ci.py`, `tests_command`, `limit_of`, the row `tests`, `mechanisms.json`, `test_home.py`, `test_hooks.py`; 3) T, J, U; 4) the baseline.
DoD:
- `python -B -m pytest forge/tests/test_budgets.py -q -p no:cacheprovider`; `python -B -m pytest forge/tests/test_code_key.py -q -p no:cacheprovider`; `python -B -m pytest forge/tests/test_ratchets.py -k "test_ci or tests_command" -q -p no:cacheprovider`; `python -B -m pytest forge/tests/test_home.py -k "real_list or setup" -q -p no:cacheprovider`; `python -B -m pytest forge/tests/test_hooks.py -k pre_push_ci -q -p no:cacheprovider`; `python -B -m pytest forge/tests/test_log_signature.py -q -p no:cacheprovider`: green
- section 7 for size, crap and ci
- exit 0: `size_ratchet.py`, `ties.py --home`, `refs.py check`, `ci.py check --base <B>`, `python -B forge/tools/ci.py --local --head HEAD`
- Grep with a positive control: `EXTRA`, `GATES`, `VIEWS`, `GO_ROOTS`, `PRODUCT` stand in none of the eight tools

CI only, both cards: `tests` and `crap` through the feed (the token on a real runner), `test_ci_real_feed` (Linux). The full set is not run on this machine. Both cards are one branch; its volume is counted at the end of B.

**Estimates**, nonblank lines written, `estimate` (command: `git diff --numstat <B>..<H>`):

| | Code | Tests, new | Tests, changed in place | Moved |
| --- | --- | --- | --- | --- |
| Card A | 78, built by the plan review | 45 | 50 | 30 |
| Card B | 121, built by the plan review | 55 | 45 | 0 |

Data: about 3 lines, and the shrinking baseline. Lines moved between test files are not new test lines, by the ruling given for N13; the Lead confirms it for this node.

## 10. Readers

The given file, less history. Blind spots searched by Grep over `forge/{tools,hooks,board,tests}`, `measure/{tools,tests,free-path,mybooks}`, `.claude`, `.codex` for the bare names `MECH`, `ROOTS`, `EXTRA`, `GO_ROOTS`, `PRODUCT` and the module names: about 110 hits, every reader below.

| Reader | Reads | Answer |
| --- | --- | --- |
| `dispatch.py` (N5) | `ratchets.ROOTS`, `is_test`, `read_json`, `tree_names`; `size_ratchet.MECH`, `glob`; `ci.load`, `LIST_REL`, `expand` | unchanged through the bridge (F1). `ci.load` reads the general half; before N8 that is the whole list, so N5 turns it to `ci.jobs` |
| `calibration.CODE_ROOTS` through its test | `ratchets.ROOTS` | changed (section 6) |
| `universality.py`, `ties.py` | the driver, `Spec`, `update_with_record` | unchanged: new arguments have defaults |
| `worklist.py`, `words.py`, `refs.py`, `rule_cuts.py`, `carry.py`, `landing.py`, `product_docs.py`, `factory_build.py`, `install_smoke.py`, `price.py` | `base_of`, `tracked`, `files_of`, `Refuse`, `git`, `ci.commit_of` and the like | unchanged: none of these functions changes |
| `go_checks.py` | `files_of`; `budgets.json` by itself | unchanged; N8 |
| `forge/hooks/_io.py`, `forge/calibration.md`, `forge/TESTING.md`, skills `boot-diet`, `session-handoff` | names in text | unchanged |
| `git/pre-push` | runs `ci.py` with `FORGE_CI_LOCAL=1` | unchanged: the row `tests` is skipped, so the data file is not read |
| `ci.yml` | `ci.py matrix`, `check`, `--only` | unchanged |
| `forge/mechanisms.json` | rows of the eight tools and `ci:tests` | texts changed (4.5) |
| `forge/ci-jobs.json` | commands of the tools; the feed calls `crap_ratchet.write_rc('.', ...)` | the row `tests` changes; the feed stays, `write_rc` loads its own rows |
| `forge/refs.json`, `forge/baselines/vulture.json` | tokens and names of `test_ratchets.py`, `size_ratchet.py`, `lint_ratchet.py` | unchanged: the methods of `Collector` stay |
| the row `tests` by its text | `crap_ratchet.py`, `test_home.py` (the word `pytest`), `dispatch.py::job_key` (cuts at the first `{`, and skips local-false rows) | the first changed, the rest unchanged |

## 11. Forks

(a) is recommended in each, and the draft is written to it.

- **F1. `dispatch.py` reads `ratchets.ROOTS` and `size_ratchet.MECH`, and belongs to N5, which may run beside N2.** (a) Both names stay as values computed on demand from the key; N5 removes them. No name of the project, no write in N5's file, about 10 lines. Until N5, a broken `code` key makes `dispatch.py new` for a builder end in a traceback naming the key. If N5 lands first, the bridge is not built. (b) N2 changes the two places in `dispatch.py`: a second writer of a file under work. (c) N2 waits for N5: `lint_ratchet.py::measure` stays longer. In `dispatch.py`'s output the `mechanism:` lines change for `forge/project` and `forge/project/project.json` only (none -> MECH).
- **F2. A narrowed `code` that no baseline sees.** The frame says a narrowed `code` is not silent because of `check_basis`. That holds for crap, vulture and suppress. Lint and clone have no baseline file, and `tests`, `mechanism`, `go`, `product-lines`, `test-lines` and `counted_rows` have none by nature. The worst case: `measure/tests` loses the word `tests` and its tests stop running with all jobs green. (a) `size_ratchet.py`, which already holds both sides, prints a `narrowed:` line for each lost word, never red; about 8 lines; the critic reads it, as it does the `boundary:` lines of `ties`. (b) The same, red without a `ratchet-raise:` line: stronger, but it needs a record for each change of `code`, which no owner's word covers today. (c) Nothing: as silent as an edit of the constants is now.

Ruled by the Architect, 28.12.2026: F1 (a), N2 is built before N5; F2 (a), printed and never red; test lines moved between files are not new test lines, as in N13.

No other fork: each word reproduces its constant, and every constant that names the project has a key.

## 12. Small choices closed

- State in the `Spec`, not an argument of `basis()`: two tools of other nodes share the driver.
- The git hooks' glob joins only when a listed path holds that folder: a project may leave the forge's code out.
- `"`, `$`, a backtick and `%` in a `tests` path are refused: they expand inside double quotes in `sh` or `cmd.exe`.
- A duplicate JSON key in a job or mechanism row is now refused (`project.rows` is stricter than `json.loads`).

Notes for other nodes: N4: the line in `_push68`. N5: removes both bridges, turns `ci.load` to `ci.jobs`. N8: no raise line for `forge_code`.

## 13. Reading trail

- Whole: both frame parts, the drafts of N1 and N13, the readers file, `project.json`, `project.py`, the eight tools, `ties.py`, `universality.py`, `ci-jobs.json`, `budgets.json`, the baselines `ties`, `vulture`, `crap`, `TESTING.md`, `siblings.md`; the tests `test_home`, `test_budgets`, `test_ratchets`, `test_quality_ratchets`, `test_ratchets_root`, `test_log_signature`, `test_project`, `test_ties`, `helpers`.
- In part: `dispatch.py` (constants, `code_owns`, CI lines, `mechanism_paths`), `test_hooks.py` (the pre-push tests), `test_calibration.py` (head, last test), `suppress.json` (basis, ids), `mechanisms.json` (rows by Grep; long lines not shown).
- By Glob: no `*.yaml` in `forge/tools`, `forge/hooks`, `measure/tools`, `factory/tools`; nothing in `factory/hooks`, `factory/tests`; no `*.py` in `factory/tools`, `factory/data`; Go files only under `factory/tools` and `factory/cmd`. Section 7 checks all of it again.
- Not read: the bodies of the tests that reach the bridge (`test_dispatch_paths`, `test_token_tools`) beyond the lines Grep showed; the texts of the rows `ci:tests` and `lint_ratchet.py` in `mechanisms.json`; rulings D-162ZSB, D-165ZSB, W-887ZSB (taken from the brief).

- Written at the token warning ([private] of 250,000): not re-read against the code afterwards.

similar: `project.rows` reads a `null` table as "born"; a fixture that copies one tool file breaks at that tool's next import (`_push68`).
friction: `dispatch.py` reads two constants this node removes and was not in `given`: the readers list names files, not constants.
