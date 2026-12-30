# Node N6: two registries of owner words, one reader (L-705ZSB, t-11250ZSB)

designer: this file; fix round by the Architect after the plan review `forge/specs/reviews/20261227-forge-standalone-n6-two-registries-review.md` (fixes F1-F14, texts as the review gives them; N6 goes after N13, N15 after N6). Ruled by the Architect: forks 1-4 (a); question 1: N14 adds the key `plan_page`; question 2: N3 goes after N13 and N6; question 3: the notes stand in the frame, part 2; the reported contradiction: the draft is right, N6 also owns the keys `words.py` and `worklist.py` read
frame: `forge/specs/20261227-forge-standalone-phase1-frame-spec.md` (sections 4, 7) and its part 2 (sections 3, 5, 8); "frame n" points there
measurement: `forge/specs/recon/20261227-L-705ZSB-n6-merge-driver.md` ("the measurement")
Память: «два реестра слов; перенос записи между реестрами; драйвер слияния» / «forge-words.yaml; promote; merge driver; two registries» -- ничего по этой теме
variety: none -- no line under `factory/` changes; "what if the project is built another way" is answered by the keys read in section 4

## 1. Scope

The project's registry `forge/owner-words.yaml` stays. A second one, `forge/forge-words.yaml`, holds the records that ship with the forge; it is born empty here and filled in N14. `words.py` alone joins them.

Owns: `forge/tools/words.py`, `forge/tools/worklist.py`, `forge/tools/landing.py`, `forge/forge-words.yaml`, its row in `forge/mechanisms.json`, `.gitattributes`, `.gitignore`, `forge/tests/test_words.py`, `test_worklist.py`, `test_landing.py`, `test_landing_store.py`, `test_home.py` (N13 creates it, so N6 goes after N13), and the rows of these files in `forge/baselines/ties.json`.

Invariants of the frame in play: I1 (nothing strict outside the home), I2 (same output here, except the lines section 4 names), I3 (no default for a key), I4 (one reader, one writer per store), I6 (an id means one record).
Invariants of `factory/RULES.md`: none touched.

| Check added or altered | Owner served | Class |
| --- | --- | --- |
| `words.py check`: an id in both registries | data (code) | xref |
| the same: a general file cites a project record (listed until N14) | data (code); which records are general is the Lead's | xref |
| merge driver and `check --base`: a record gone from one file is moved or lost | data (code) | presence |
| `landing.py`: a record in neither registry at head (fork 2) | data (code) | presence |

Direction of error. The rule "moved" makes a loss check more lenient, so it errs red: a move counts only when the same bytes were read in the other registry of the same side. Adversarial inputs, each a test row: the other copy differs in one field; the other registry is unreadable; the commit offered as "theirs" is another commit.

## 2. `words.py`: reading and resolving

`import project` and `import ties` stand **inside** the functions that use them: `test_hooks.py::tools_of` and `test_dispatch_line.py` copy only `journal.py` and `words.py` into a fixture, and the hook `git/pre-push` loads `words.py` alone.

Constants: `FORGE_REG = "forge/forge-words.yaml"`, `REGS = (REG, FORGE_REG)`, `OTHER = {REG: FORGE_REG, FORGE_REG: REG}`, `STRICT = False` (N14 turns it on). `Halves` is a namedtuple `(own, forge)` of record lists.

| Function | Behaviour |
| --- | --- |
| `read_raw(root, rel=REG)` | As today, for either file; an error names `rel` |
| `read_halves(root)` -> `(Halves, error)` | Both files through `parse_bytes(raw, rel, False)`. The project's file absent: today's error. The forge's file absent: an empty list (section 4 lists it). Either unreadable: `(None, error)` naming that file; a half-read pair is never returned |
| `same(a, b)` | True when both are records and `json.dumps(x, ensure_ascii=False)` of each is equal: the bytes `render` writes for a record. Used for every "byte for byte" of this node |
| `in_both(halves)` | The ids that stand in both lists, sorted |
| `joined(halves)` | Forge records first, then the project's. A project record that is `same` as the forge record of its id is left out, so a cut `promote` does not double it; a different one stays |
| `read_registry(root)` | `joined` of `read_halves`; signature and error form unchanged |
| `resolve_id(root, rid)` | Unchanged for callers; computed on the joined list |
| `id_cause(root, rid, kinds)` | Reads once. First cause: `stands in both forge/owner-words.yaml and forge/forge-words.yaml`. Then today's causes, texts unchanged (`test_budgets.py`, `test_hooks.py`, `test_ratchets.py` and `test_worklist.py` pin them) |
| `lookup` (`show`, `resolve`) | An id in both: that same text plus the door of section 4, exit 1. Otherwise as today over the joined list |

Forge records come first because a project record may supersede or rest on one ("names no earlier record" counts them as earlier). `by_id` and `superseded` do not change; they receive the joined list, so both count both files.

**`registry_findings(records, earlier=(), scopes=None, shipped=frozenset())`.** `earlier` are records known before the first one, less those whose id is in `records`; `known`, `superseded` and the existence test see them, but they are not judged. `scopes` is the set of legal scope words; `None` leaves the value unjudged (the merge). For an id in `shipped`: any scope word passes, and ids in its `executed_in` are not judged. `problems` and `common_problems` take `scopes` as a last parameter.

## 3. `words.py`: writing

**The gate.** Split today's body of `add`: `barred(root)` returns the refusal text of a linked worktree or of `merge_block`, else `None`; `locked(root, fn)` takes the journal lock, runs `fn` and gives today's "registry busy" text and exit 1. `add` and `promote` use both; the order and texts of `add` stay. `write_registry(root, rel, records)` is the one place that writes a `.tmp` file and replaces.

**`add`** writes `REG` only. In `append`: the project's half is read canonical as today; the forge's half through `parse_bytes(..., False)`, its error a named problem. `judged_record` numbers over the ids of both files; `problems` gets `by_id(forge + own)`; the rendered file is the project's records plus the new one.
Scope word: `forge`, `both` and `unknown` need no key. Any other word reads `product_scope` through `project.read`; a `project.Broken` is one named problem of the call. So a broken data file does not block recording a word of the forge.

**`promote [--dry-run] (<id>... | --cited)`.**

Closure. From each named id, follow until nothing new is found:

| Field | Code it comes from |
| --- | --- |
| `supersedes` | `words.py::common_problems`: `sup = rec.get("supersedes")`, "names no earlier record" |
| `rests_on` | `words.py::decision_problems`: `rest = rec.get("rests_on")`, "must be a list of existing W-ids" |
| W-/D- ids in `text`, `basis`, `executed_in`, `open` | `words.py::REC_FIELDS = ("text", "basis", "executed_in", "open")`, read by `registry_findings` through `judged_texts` and `CITE_RE`; `closure` uses the same constant |

Not followed, since no check judges ids there: `words`, `asked`, `carrier`. Not followed either: the successor of a moved record (fork 1).

`closure(ids, records)` returns `(set of ids, problems)`; an id a record names that stands in neither file is a problem naming the record and the field.

Steps:
1. Ids together with `--cited`, or neither: a usage error, exit 2. `--dry-run` takes no gate and no lock and writes nothing; steps 2 to 5 and 7 hold for it too. A real run takes `barred`, then the rest under `locked`.
2. `forge_home` is read; `false` is refused: `the shipped registry changes only where the forge is developed`.
3. Both files are read canonical. An absent forge file is refused (`restore it from git`), never created: it may have held records.
4. Problems, all named in one refusal (`refusal_text`), nothing written: a named id in neither file; a named id already in the forge's file and not in the project's; an id of the closure in both files with different bytes; the problems of `closure`.
5. The move set is the records of the project's file whose id is in the closure, in that file's order. The forge's file gains those it does not hold yet; the project's file loses all of them. Records reached that already stand in the forge's file only are left there.
6. Write the forge's file, then the project's. Print `promoted <n>: <ids>`; for a dry run `would promote <n>: <ids>`.
7. For each moved record whose successor stays behind, print `<id> is superseded by <id>, which stays in forge/owner-words.yaml`.

A cut between the writes leaves equal copies in both files: `check` is red, and the same command finishes, because step 5 only takes the copies out of the project's file.

`--cited`: the ids are those `general_cites` (section 4) finds that stand in the project's file. A cited id in neither file is printed as `<file>:<line>: <id> no such record` and does not stop the run. None left: `nothing to move`, exit 0.

Exit: 0 done, dry run or nothing to move; 1 busy; 2 refused or cannot judge.

**`create_empty(root, rel=REG, text=None)`** for N7: opens the file with mode `xb` and writes `text`, by default `render([])`. It returns `None`, or `<rel> exists: restore it from git, or remove it yourself` with nothing changed; an empty file counts as existing. `worklist.py::create_empty(root)` returns `words.create_empty(root, LIST, render([], []))`, a list sealed by its own `render`. N7 looks at all targets first, then calls both.

The module docstring, `add_help` (scope: `the project's product_scope | forge | both | unknown`) and the parser gain `promote`.

## 4. `words.py check`

`settings(root)` returns `project.read(root, ("forge_home", "project_files", "product_root", "product_scope", "product_design"))`. `check` calls it once; `project.Broken` prints `cannot judge: ...`, exit 2. The values and the halves go to a namedtuple `Book(records, shipped, cfg)`, where `shipped` is the set of ids of the forge's file. `rule_files`, `cite_findings`, `line_findings`, the two work-list functions, `factory_design_findings` (renamed `design_findings`) and `citation_findings` take the book; `exist_findings` still takes records.

| Today's constant or condition | Becomes |
| --- | --- |
| `WALK_TOPS` with `"factory"` | `.claude/agents`, `forge`, and `product_root` when not null |
| `SCOPES` | `product_scope` when not null, then `forge`, `both`, `unknown` (this order keeps today's text) |
| `rel.startswith("factory/")` in `cite_findings` | a mismatch is: scope `forge` and `rel` under `product_root`; or, at home with `product_root` not null, any other scope and `rel` not under it. Outside the home a page may cite a word of the product's scope. `both`, `unknown` and the work list: as today |
| `FACTORY_DESIGN` | `product_design`; null: `listed: this project keeps no product design: not judged`; a path that is not there: `product design absent: not judged` |
| skipped by `rule_files` | also `FORGE_REG`: its records are judged by `registry_findings` |
| `PLAN` | stays; question 1 |

"General file" means `not project.covers(project_files, rel)`.

| Finding | At home | Outside |
| --- | --- | --- |
| An id in both files, equal bytes | red: `<id> stands in both <file> and <file> (door: words.py promote <id>, in the main checkout, finishes the move)` | red, door: `remove the copy in forge/owner-words.yaml` |
| An id in both, different bytes | red: `<id> stands in both ..., two different records (door: the Lead decides which record keeps the id)` | the same |
| An id in neither | today's line and door | the same |
| A citation of a superseded record | red, as today | listed when the file is general, the record is shipped and its successor is not; else red |
| Two records supersede one, in one file or one in each | red through `common_problems`, both named | the same |
| Scope of a cited shipped record; scope value and ids in `executed_in` of a shipped record | as today | not judged: they speak of the home |
| A general file cites a record that stands only in the project's file | `STRICT` false: one line `listed: general files cite <n> records of forge/owner-words.yaml (words.py promote --dry-run --cited names them)`; true: red per citation, `<file>:<line>: <id> stands in the project's registry (door: words.py promote <id>)` | legal, no line |
| The forge's file absent | `listed: forge/forge-words.yaml absent: read as empty` | the same |

`general_cites(root, cfg)` returns `[(file, line, id)]`, or `None` when git cannot list the files (`check` lists "not judged", `--cited` is exit 2). It reads tracked files that `project.covers(ties.GENERAL, rel)` takes, less `project_files`, less `exempt_path`, less both registries, less binary ones, through `text_lines` and `CITE_RE`. It is wider than `rule_files` on purpose: `.claude/skills/` cites word records today and is not walked by `check`. Fixtures under `forge/tests` stay out (`EXEMPT_DIRS`).

The merge functions print nothing of the above; `check` is the guarantee, because git calls no driver for a file only one side changed.

## 5. The merge of a moved record

### 5.1 The rule, in `words.py::merge3`

`merge3(base, ours, theirs, others=(None, None), inner=False, rel=REG)`; `rel` is the file being merged, and `OTHER[rel]` is the `<other file>` of every text below; `others` holds the other registry's records of our side and of theirs, `None` for a side that could not be read. It stays pure. For a base record **gone** on a side:

- *moved*: the side's other registry was read and holds a `same` record;
- *lost*: it was read and holds none, or a different one;
- *unknown*: it was not read.

| State of a base record | Result |
| --- | --- |
| present and equal on both | kept, as today |
| changed on a side, whatever the other did | `changed on <side> outside words.py`, as today |
| lost on a side | `<id>: present at the base, gone on <side>`, as today; with a different copy there: plus `; <other file> holds other bytes` |
| moved on at least one side, no side lost | left out of the result, also when one side still holds it or is unknown |
| gone, no side moved, one or two unknown | the text of 5.3 |
| gone on any side, `inner` | kept in git's virtual base, no problem: the outer merge judges it |

"Moved on ours, unknown on theirs" is safe: our side's other registry holds the record and its own merge is a union.

An id that is not at the base, added on one side and already moved on the other (a squash landing between them), stays in the union: it then stands in both files, `check` is red and `promote` finishes. It is not left out: where the other side reverted a promote, the two merges together would lose it.

After the union, `registry_findings(merged, earlier)` runs as today, `earlier` being the records of both others, each id once. A finding already on a side is still no conflict: `own` is `registry_findings(ours, others[0] or ())` and the same for theirs. So a new record of theirs that rests on a record we moved is judged as resting on an existing one, and two successors, one in each file, are named when the driver sees both.

### 5.2 Which commit is a side, in `worklist.py`

`Store` gains the field `other`, `None` for the work list. `STORES` gets a row for each of `words.OTHER`, both built by one helper; their `inner` calls `merge3` with `inner=True`. `merge_bytes(path, o, a, b, inner=False, others=(None, None))` passes `others=others, rel=path` only to a store with `other`.

`side_other(rev, path, raw)` -> records or `None`: with `git cat-file blob <rev>:<path>` run in the working folder, the answer must equal `raw`, the bytes git gave the driver; then the other registry is read by `git_list(".", rev, other, words.parse_bytes)`, absent there being `[]`. Any other outcome is `None`. The byte test refuses a commit whose copy of this path differs (`git merge-tree` in `landing.py::auto_merge` runs with a `HEAD` that may be no side). It cannot refuse another commit with the same bytes at this path: a `GITHEAD_` variable inherited from an outer process could pass a lost record as moved. Git set none in a rebase or cherry-pick, and fork 2 is red on such a loss.

| git command | Ours | Theirs | A record gone on ours | A record gone on theirs only |
| --- | --- | --- | --- | --- |
| `merge` | `HEAD` | the sha in the name of the one `GITHEAD_<sha>` variable (Windows gives it in capitals: lower-case it) | moved or lost, judged | moved or lost, judged |
| `rebase` | `HEAD`, the new base | no variable: unknown | moved or lost, judged; the usual case, main moved records under a branch | stops with the door of 5.3: the replayed commit itself promotes |
| `cherry-pick` | `HEAD` | no variable: unknown | the same | the same: the picked commit itself promotes |
| `pull`, `merge --squash`; `rebase --apply`, `rebase -r`, `pull --rebase` | as `merge`; as `rebase` | the same | the same | the same |
| `revert`, `stash pop` | `HEAD` | unknown | judged | the door |
| `checkout -m`, `merge-tree` | `HEAD` when the byte test passes, else unknown | unknown | judged, or the door | the door |
| any other, an older git | `HEAD` when the test passes | one `GITHEAD_` that passes it; two: unknown | judged, or the door | judged, or the door |
| octopus | the driver is not called: git stops on the conflict | | | |

The driver's command in git's config does not change (fork 3). With both sides unknown and no record gone, the result is today's.

### 5.3 The door

`<id>: present at the base, gone on <side>; git names no commit of that side here or its <other file> cannot be read, so a move to <other file> cannot be seen (door: use git merge in place of a rebase or cherry-pick; or run words.py promote <id> in the main checkout on the side that still holds it, commit, repeat; a broken forge/forge-words.yaml: restore it from git on that side)`. (Text ruled by the Lead, 28.12.2026, fix F5 of `reviews/20261228-forge-standalone-n6-build-review.md`.) That door is for `rel == REG`. For `FORGE_REG` `promote` refuses (the record is already there), so its text ends: `(door: a revert of a promote: see that <id> stands in forge/owner-words.yaml, take its line out of forge/forge-words.yaml keeping the form of words.render, git add both files, continue; if it does not stand there, abort)`. Measured: a `git revert` of a promoting commit stops here when both files changed since. The driver exits 1, and `stop` adds today's `DOOR` with the abort. The second door works because the record is then moved on ours, by the table of 5.1.

### 5.4 The CI check, `worklist.py::store_loss`

Same rule, the side being the merge commit: an id of the parent that is gone from the path at the commit is **moved** when the other registry at that commit holds a `same` record; else today's line. The other registry is read only when an id is gone; unreadable there: the `why` of cannot judge, exit 2. `merge_losses` runs over the three rows of `STORES` unchanged. A parent without the forge's file: nothing to lose.

## 6. Other changes

**`worklist.py`**
- `words_at(root, ref)` -> `({path: records}, None)` or `(None, (path, text))`, `text` being `git_list`'s error: both registries at a ref; a path absent there is left out. `left_behind` returns the text as its `why`; `landing.py::stored` keeps its form `<path> at <point>: <text>`. `left_behind` takes the base from it: `words.REG` absent keeps today's line; `seen` is the ids of both files. Without this every promoted record would read as a new word that names cards.
- Chat language (frame 3.4). `not_in_chat_language(root, text)`: false when `RUSSIAN_RE` finds a letter, with no file read; else it reads `chat_language`: `ru` true, another language false, `project.Broken` becomes `Refuse`. Its two callers are the checks "holds no Russian" in `question_value` (which gains `root` from `plain_values`) and `held_fields`; their texts stay.
- `PRIORITY_RULE`: "the factory works without it" becomes "the product works without it".

**`landing.py`**
- `stored` returns `({id: record}, {id: path})` over both registries at a revision (through `worklist.words_at`), so a field is compared by id when its record moved between the merge base and head. A row names the file the record stands in at head.
- `reverted`: the early exit compares the object ids of both paths; `words.REG` absent at either end is still not parsed, the forge's file absent at the merge base is legal. `history` gets both paths in its pathspec. A shallow or unparsable store: exit 2 as today, naming its file.
- `judge`: a conflict marker in either registry skips `reverted`. `kept`: the note for `words.REG` holds for both.
- Fork 2: an id of the merge base in neither file at head is red under its own title, `record(s) of the merge base in neither registry`, exit 1; door: `restore it from the merge base; if the removal was meant, add a commit with a line "kept: <record id>"`. It is cleared by such a line in any commit of merge base..head (`declared_in`).
- Docstring: the two files; "56 factory files gone" becomes "56 files gone".

**`forge/forge-words.yaml`**: exactly the bytes of `words.render([])`.

**`.gitattributes`**, in this order (git takes the last match, so the order carries meaning):
```
# worklist.py merge is git's merge driver for the sealed stores (config merge.forge-store.driver, words.driver_want; N2 of the landing spec)
forge/worklist.yaml merge=forge-store
forge/owner-words.yaml merge=forge-store
forge/forge-words.yaml merge=forge-store
# no line-ending conversion anywhere: <today's comment, its last sentence "Later lines narrow this for the project's code.">
* -text
# project lines
<today's lines from `factory/bin/** binary` to `forge/factory-build.json text eol=lf`, unchanged>
```
**`.gitignore`**: `logs/budget/`, `__pycache__/`, `logs/journal/headers/`, then `# project lines`, then `factory/bin/`.

**`forge/mechanisms.json`**, one row, `"id": "forge/forge-words.yaml"`:
- protects: the owner's words and decisions that shipped rules cite travel with the forge, apart from a project's own;
- origin: L-705ZSB and the frame of 27.12.2026;
- cost: one more small file read by every reader of the registry;
- pays: the Lead, who promotes a record that a general rule cites;
- detector: the CI row `words`, red on an id in both files; the rows of `test_words.py` in the CI job `tests`;
- skip: `words.py check` reads it on every pull request and push to main under `all-green`.

**`forge/baselines/ties.json`**, last step: `ties.py --update`. The rows of `.gitattributes`, `.gitignore`, `landing.py`, `worklist.py::factory` and `test_words.py::factory` go. The two rows of `words.py` stay because of `PLAN` alone (question 1); reword every other mention in that file ("the product", "the forge").

## 7. Tests

Fixtures: `test_words.py::world` writes a full data file from `test_project.doc` (product root `bakery`, scope `crumb`, home true, `project_files` with the project's paths); its rows with `factory/...` paths and the scope `factory` change to those names, and `forge/FACTORY.md` to the fixture's `product_design`. `test_worklist.py::box` writes the same file. By the frame's notes, the three places that copy the real `worklist-rows.yaml` write one invented rows file from a shared helper, and `test_check_coverage_live_rule` moves whole to `test_home.py`. No new `noqa`. `expected from:` names the section of this draft. Write the rows in this order until the test lines reach the code lines, and name each row left out: T1, G1, T3, G2, T2, G3, S1, T4, T5, T7, T8, G4, G6, T9, T10, G5, T6.

`test_words.py`
test: T1 `merge3`, one table over 5.1: moved on ours, on theirs, on both; moved on one and changed on the other; lost; the other copy with one field changed; unknown; moved and unknown; inner; theirs' new record rests on a record we moved; two successors, one in the other file
test: T2 `promote`: a decision that supersedes one record, rests on a second and names a third in `open` moves with all three; each moved line stands byte for byte in the new file, the rest of the old file is unchanged, `check` is green after
test: T3 cut: the second write fails (`os.replace` patched); both files hold the record, `check` is 1 and names both and the door, `resolve` is 1; a second `promote` is 0 and `check` is 0
test: T4 `promote` refused, both files' bytes unchanged: already there; unknown; both in one call named together; two different copies; a file not canonical (a doubled key); the forge's file absent; `forge_home` false; a linked worktree; a stopped merge
test: T5 `check` over both files, a table of (own, forge, home, files, exit, piece): in both, equal and different; in neither; a project record that supersedes and one that rests on a forge record is 0; two successors, one in each, is 1 naming both; a general file citing a forge record the project superseded is 1 at home and `listed`, 0, outside; the same citation in a project file is 1 outside
test: T6 battery table below, for the forge's file
test: T7 `add`: the number is one above the largest of either file; the forge's bytes do not change; `supersedes` a forge record is taken; a product scope with no data file is refused by name, the scope `forge` is written without it
test: T8 a general file citing a project record: `STRICT` false one `listed` line, 0; true 1 with file, line and door; `forge_home` false neither; `promote --dry-run --cited` prints the same ids, a skill's among them and a fixture's not, and writes nothing
test: T9 `product_root` null while `product_scope` is `crumb`, an owner-scoped `crumb` word cited in `CLAUDE.md`: 0; the same outside the home with `product_root` set: 0; all three keys null: 0, the design "not judged", 0; a broken data file is 2 with its text
test: T10 `create_empty` of both stores: the file reads as an empty store; an existing one, an empty file included, is named and unchanged

`test_worklist.py` (real git, the existing `clone` fixture, whose world gains the forge's file)
test: G1 a record promoted on one side while the other side adds a record, `merge`, in both directions: exit 0, the record stands once and in the forge's file, the added one in the project's, `words.py check` 0, `check --base` 0 against each parent
test: G2 `rebase` and `cherry-pick` of a commit that adds a record onto a side that promoted: exit 0, the same end state; of the promoting commit onto a side that added one: git stops, the output holds the id and the door; after the abort and `promote` on the receiving side, the rebase drops the commit and the cherry-pick stops as empty; a `revert` of a promoting commit after both files changed: exit 1 with the door of the forge's file
test: G3 `store_loss`: a merge commit concluded by hand without the record in either file is red; with a changed copy in the other file red; with the same bytes 0; the other file broken at the commit is 2
test: G4 the commit in the `GITHEAD_` variable is another commit (its registry differs): unknown, the driver exits 1 with the door, `%A` unchanged; two such variables: the same
test: G5 `left_behind`: a promoted record that names an open card is no new word; an added one still is
test: G6 `chat_language` `en`: a question and `--probe-action` with no Russian are written; `ru`: refused as today; a broken data file: refused by name, while a Russian text is written

`test_landing_store.py`
test: S1 a record moved between the merge base and head: 0; moved and one field put back to an earlier value: 1, naming the forge's file; in neither file: 1, and 0 with a `kept:` line; a conflict marker in the forge's file: 1; that file unparsable at head: 2

### Battery `record-file`, for `forge/forge-words.yaml` (T6)

The reader is the existing `parse_bytes`; the project's file has its rows in `test_check` already.

| Battery row | Row and expected result of `check` |
| --- | --- |
| absent file | read as empty, listed, 0 |
| empty file | `broken syntax`, naming this file, 2 |
| a key absent | no `records`: `not a words/2 registry`, 2; a record without `asked`: red, 1 |
| a key null | `records` null: 2; `supersedes` null: legal; `scope` null: red, 1 |
| a value of the wrong type | `records` an object, or a row that is no object: 2; a numeric `id`: red, 1 |
| a very large file | not applicable: a registry has no size rule, it only grows; the project's file is read whole today |
| a duplicate key | the reader takes the last, as today; a writer refuses the file as not canonical (T4) |
| an unknown extra key | in a record: `unknown field`, 1; at the top: read, refused by a writer |
| a value out of range | scope `x`: 1 at home, not judged outside |
| a new key read through an existing reader | not applicable: no key is added |
| a row valid under the old table that a new release no longer permits | a shipped record with the scope word of its home, read in another project: 0; schema `words/1`: 2 |

The data file `project.json` reaches these tools only through `project.read`; its battery stands in `test_project.py`, and T7, T9 and G6 hold each tool's outcome.

### Edges

| Edge | Outcome, exit | Test |
| --- | --- | --- |
| id in both; in neither | red naming both, 1; today's line, 1 | T5, T3 |
| `superseded`, `supersedes`, `rests_on` over both files | counted; 0 | T5, T7 |
| outside the home, a superseded forge record cited by a general file | listed, 0 | T5 |
| strict check until N14 | listed, 0 | T8 |
| promote with closure, byte for byte | 0 | T2 |
| cut between the writes | `check` 1; second run 0 | T3 |
| id already there, or unknown | named, nothing written, 2 | T4 |
| `add` writes only the project's file | 0 | T7 |
| gone on one side: moved only with the same bytes on the same side | merged 0; else conflict 1, CI 1 | T1, G1, G3 |
| the other side's commit unknown | driver 1 with the door | G2, G4 |
| two successors after a merge | driver 1 when it sees both; `check` 1 always | T1, T5 |
| linked worktree | refused, 2 | T4 |
| callers keep their calls | their own tests, unchanged | the DoD's run |
| store creation where the target exists | named, unchanged | T10 |
| `chat_language` other than `ru` | not judged, 0 | G6 |

## 8. Otherwise

| Choice | A case it does not name |
| --- | --- |
| the two registries | a third file is read by nobody; `--cited` and `check` name the ids nobody holds |
| closure fields | an id in `words`, `asked` or `carrier` stays behind unseen, as `check` does not judge it |
| git commands of 5.2 | the last row: judged when the bytes prove the side, else the door |
| scope words | named in the refusal with the legal ones |
| chat languages | every value but `ru` is not judged |
| a git fault | the driver: unknown side; `check --base`, `landing.py`: exit 2; never green |

## 9. Readers

The Lead's list (`forge/specs/recon/20261227-L-705ZSB-n13-n6-readers.md`, N6), live names only.

| Reader | Answer |
| --- | --- |
| `ratchets.py` (`id_cause`), `git/pre-push` (`id_cause`), `carry.py` (`resolve_id`), `memory.py` (`read_registry`, `superseded`, `judged_texts`), `board/answers.py`, `board/check_coverage.py` (`read_registry`) | Unchanged: same calls, now over both files |
| `refs.py` (`read_registry`, `line_refs`, `twin_note`, `CLOSED`, id texts) | Calls unchanged here. N3 owes two things: question 2 |
| `journal.py` (late import, refusal text), `retro.py`, `dispatch.py` | Calls unchanged. `journal.py::clone_ids` is N7's by the frame. `dispatch.py::RECORDS` must gain `forge/forge-words.yaml`: N5 |
| `board/serve.py` | Its `add` call: unchanged. `snapshot` reads the project's file by path, a second reader, and drops a card's decision that is not there without a word: after N14 that is 59 cards of today, all closed. N15 reads through `words.read_registry` and puts both files' bytes into `revision`, before N14 |
| `replay.py` (`REG`, `render`, `driver_keys`) | Unchanged |
| `session_start.py` (`DRIVER_READ`, `driver_gaps`, `worklist line`) | Unchanged: the driver's command stays |
| `landing.py`, `worklist.py` | Changed here |
| `board.js`, `board/digest.py`, `foreign_write.py`, `board-data.yml`, `worklist-rows.yaml`, `carriers.json` | Unchanged: they name the tools or use commands that stay |
| `forge/models/writers/joint.json`, `Worklist.tla`, `test_writers_model.py` | Unchanged: every function they name keeps its name (`driver`, `merge_record`, `stop`, `driver_keys`); the model leaves the word store out |
| `ci-jobs.json` | Unchanged: rows `words`, `worklist`, `landing` keep their commands |
| `mechanisms.json`, `baselines/ties.json` | Rows, section 6. `suppress.json`, `vulture.json`: no row changes |
| Rule texts: `CLAUDE.md`, `COORDINATOR.md`, `CLOUD.md`, `PRINCIPLES.md`, `calibration.md`, `rule-origins.md`, `FACTORY.md`, five skills | Unchanged here. `CLOUD.md` names the stores GitHub cannot merge: N9 adds the third |
| `.gitattributes`, `.gitignore`: `ties.py`, `replay.py`, `test_worklist.py` (copies), `test_ties.py`, `test_landing_store.py`, `test_product_docs.py` | Unchanged: the head `# project lines` is what `ties.py` waits for |
| the same: `release.yml`, `factory-build.json`, `test_factory_build.py`, `factory/**` | Unchanged: they mean the package's own files or fixtures of that name |
| tests that import or copy the tools: `test_hooks`, `test_dispatch_line`, `test_serve`, `test_start_tools`, `test_token_tools`, `test_refs`, `test_dispatch_paths`, `test_budgets`, `test_ratchets` | Unchanged: pinned texts stay, imports stay late |

Blind spots. Grep of `read_registry`, `words.REG` and the resolver names over `forge/tools`, `forge/board`, `forge/hooks`, `measure/tools`, `forge/tests`: no reader beyond the table. Private names (`rule_files`, `cite_findings`, `SCOPES`, `FACTORY_DESIGN`, `STORES`, `merge_bytes`) over the same roots and `forge/models`: used only in the owns, with one comment in `ratchets.py`. `measure/runs/**` calls `worklist.merge3` in old experiments: history. A built path: `test_worklist.py` joins `"forge", "owner-words.yaml"`, in the owns.

## 10. Estimate and DoD

`estimate`, nonblank lines added (`git diff --stat` of the branch): code 300 (`words.py` 190, `worklist.py` 85, `landing.py` 25); tests 270; data 15.

builder's DoD:
- `python -B -m pytest forge/tests/test_words.py forge/tests/test_worklist.py forge/tests/test_landing.py forge/tests/test_landing_store.py -q -p no:cacheprovider` green
- `python -B -m pytest forge/tests/test_ratchets.py forge/tests/test_refs.py forge/tests/test_serve.py forge/tests/test_ties.py forge/tests/test_hooks.py forge/tests/test_dispatch_line.py forge/tests/test_budgets.py -q -p no:cacheprovider` green with no edit of them
- `python -B forge/tools/words.py check` before and after: exit 0 both times; the only new line is the `listed:` one of section 4, and the design line only if its wording shows
- `python -B forge/tools/words.py promote --dry-run --cited` exit 0, its count in the report; `git status` shows no change after it
- `python -B forge/tools/worklist.py check --base origin/main`, `ties.py --home`, `project.py check`, `size_ratchet.py`, `refs.py check`, `lint_ratchet.py`, `clone_ratchet.py`, `suppress_ratchet.py` exit 0; and `vulture_ratchet.py` with no new row: it counts by name, and `worklist.py::create_empty` calls `words.create_empty`
- `git check-attr merge eol -- forge/forge-words.yaml factory/go.mod` prints `forge-store` for the first and `lf` for the second
CI only: `tests`, `crap`, `vulture`.

Landing: an open branch cut before N6 merges main with its own older `worklist.py`, which has no row for `forge/forge-words.yaml`. The file is new and only main holds it, so no driver is called for it until N14 writes records. Branches open at N14 must have merged N6 first; a line for N14.

## 11. Forks

All ruled (a).

1. A moved record whose successor stays behind: the pair is printed, the successor is not followed.
2. A record deleted by an ordinary commit: red in `landing.py`, cleared by a `kept:` line.
3. Theirs in a rebase or cherry-pick: only by `GITHEAD_`; a replayed `promote` stops with a door.
4. `executed_in` is in the closure.

Questions for the Lead:

1. **`words.py::PLAN`** is the path of this project's plan and holds two of its names. No key of N1's table covers it. Another project works without one: `check` opens the plan only when BOOT holds a `(plan <h>)` line. Recommended: N14 adds a nullable key `plan_page` to `project.py` and `project.json`, since it writes `words.py` anyway and lands alone, as a change of `project.json` must. Otherwise N6 does it, and its owns gain those two files. Until then the two baseline rows stay.
2. **What `refs.py::words_findings` owes.** The frame wants it silent on shipped records outside the home, and it prefixes every record with `words.REG`, wrong for a forge record. `refs.py` is N3's, and N3 needs `words.read_halves` from here. Recommended: N3's row reads "after N13 and N6", and its draft takes both. Nothing is wrong meanwhile: the forge's file is empty until N14.
3. **Notes to other rows**, if accepted: N5 `RECORDS`; N15 `serve.py::snapshot` (section 9); N9 the store list in `CLOUD.md`; N14 `STRICT = True`, and the branches line of section 10.

Contradiction reported: the brief lists the registries only, while the frame marks the edge `chat_language` as N6's (part 2, section 5) and lists `words.py` as a reader of five keys (3.1), and no other code node owns these two files. The draft covers both, about 45 of the 300 lines.

## 12. Small choices closed

- `promote` is refused outside the home: an update would replace the shipped file and lose the record.
- An absent forge file reads as empty and is said; a citation of a record it held is then red by itself. `promote` does not create it.
- Existing causes keep "not in forge/owner-words.yaml": the frame keeps today's line, and the tests pin it.
- One count line, not one line per citation, while the strict check is off.
- `add` and the chat-language check read the data file only when the answer depends on it.

similar: `ties.py::GENERAL` is reused as the one list of general places; "refuse when it exists" is one function for both stores; the byte test of a side is a sibling of `landing.py::kept_sides`, which also trusts bytes, not names.
friction: whether `words.py` and `worklist.py` move to the data file's keys in N6 is said only by the reader column of 3.1 and one edge row, not in N6's row.

Reading trail: in the first version of this draft, commit e71a583431fb, section 13; cut here for room.
