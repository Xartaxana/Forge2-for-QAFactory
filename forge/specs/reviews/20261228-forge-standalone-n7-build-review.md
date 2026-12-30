# Build review of N7, starting a project (t-11344ZSB)

n7 build, start_project.py and journal.py (t-11342ZSB): fit_with_fixes -- F1, F2, F3; the build holds sections 2 to 6 of the draft
blocking findings: 0; all three are for this round, the ready texts were run
failure_class: F1 capability; F2 spec (the walk's root holds no tools); F3 tooling (older than this node)
class completeness: axis 1 walked: readers of `forge_home` and `first_task` (all through `project.read`), creators of a file only when absent (one, `words.create_empty`); neighbours: each target and folder, race, bare, subfolder, worktree, product names

Judged: `349d38c0f..d5068e62e`, in clones under `scratchpad/t-11344ZSB-1`. The branch is not on origin, so there is no CI run to read: the ratchets are unjudged here.

## Findings

**F1. Fix before merge. A failed write prints a broken line, and can tell the person to remove their own file.** `forge/tools/start_project.py:168-169`. Run with a full disk at the fourth write:
`...; remove what is written, and forge/BOOT.md if it stands,, then run again` (two commas; the draft has one).
Run where the person has a file named `forge/project`, `forge`, or `logs/journal`: `written: none; remove what is written, and forge/project if it stands,, then run again`. The draft gives that clause because "the file may have been opened and not filled", which is true of a target only. No test sees either: the row looks for half of the sentence.

```python
    except OSError as exc:  # a target may have been opened and not filled; what stands in a folder's place is not this run's
        return unfinished(path, exc, written, ", and %s if it stands" % path if path in TARGETS else "")
```

`test_start_project.py`, `test_a_run_cut_at_each_write_names_what_stands`, in place of the two asserts after `out = ...`:

```python
    assert "not finished: %s: disk full; written: %s; remove what is written, and %s if it stands, then run again\n" % (
        EIGHT[n], ", ".join(EIGHT[:n]) or "none", EIGHT[n]) in out
```

`test_a_file_in_place_of_a_folder`, last line:

```python
    assert "not finished: forge/project: " in out and "written: none; remove what is written, then run again" in out
```

**F2. Fix before merge. Row 9 of the walk checks nothing about the work list.** `forge/tests/test_start_project.py:69`. The assert `"no cards yet:"` fits both texts of `refs.py`. Probe 3: with `has_record` never looking at the list, the walk stays green. The other text's only row (`test_project_tools.py:26`) uses an owner word, so the list half is held nowhere. In place of line 69, with `import shutil` after `import os`:

```python
    for part in ("tools", "board"):  # as in a real project: refs.py asks the root's own list tool
        shutil.copytree(os.path.join(os.path.dirname(os.path.dirname(journal.__file__)), part), root / "forge" / part)
    assert "no cards yet: card ids not judged" in call("refs.py", "check")
```

With it the same mutant is killed. The walk takes 4.1 s, the file 7.8 s.

**F3. Fix in this round; outside this builder's owns, so the Lead widens them. `ties.py --update` rewrites the Cyrillic name as `\u` escapes.** `forge/tools/ratchets.py:485`, and its twin `forge/tools/suppress_ratchet.py:113`. A defect of the tool, not of judgment: the value reads back equal, but each update turns a readable name into codes and adds a false line to the diff. Smallest fix, `ensure_ascii=False` in both:

```python
        fh.write(json.dumps(data, ensure_ascii=False, indent=2) + "\n")
```
```python
        json.dump({"basis": mod.basis(), "rows": new}, fh, ensure_ascii=False, indent=2)
```

Run: the update then gives, byte for byte, the file the builder repaired by hand; all 4 files of `forge/baselines/*.json` keep their bytes when written this way. Row, in `test_ties.py::test_the_baseline_holds_one_row_per_file_and_name` (red without the fix, green with it; `from pathlib import Path` after `import os`):

```python
    put(home.root, project.REL, doc(names=GOOD["names"] + [{"id": "loaf", "kind": "regex", "value": "хлеб"}]))  # first line
    # in place of the `with open` pair:
    text = Path(home.root, ties.SPEC.rel).read_text(encoding="utf-8")
    assert [r["id"] for r in json.loads(text)["rows"]] == ["forge/one.md::crumb", "forge/two.md::crumb"] and "хлеб" in text
    # after the second --update:
    assert "хлеб" in Path(home.root, ties.SPEC.rel).read_text(encoding="utf-8")  # both writers keep the letters as written
```

replacement texts: F1, F2, F3 re-read and run. F1's inputs: a fault at each of the 8 targets, a file in place of a folder, another run's file.

## The walk, made by me (root `новый проект`, no commit)

| Row | Draft | Got |
| --- | --- | --- |
| 1 | 0; five `not there:`; 23 keys | the same, 24 keys (N5 added `dispatch_module`) |
| 2 | 0; BOOT, the coordinator page | the same; no `product design:`, no `other repos:` |
| 3 | 0; `0 citations` | the same |
| 4 | 0; `list` empty | the same |
| 5 | 0; `no cards yet: not judged` | the same |
| 6 | 0; `task: t-1<tag>` | `t-1KZK`; seed `first_task 1; largest t-0 from journal` |
| 7 | 0; `<id>@s1` | the same |
| 8 | 0; the id listed | `L-1KZK` listed |
| 9 | `no cards yet: card ids not judged`, then 0 | `not judged`; with a heading `refs: green`, 0 |

**Row 9 is a defect of the draft's walk.** `refs.py::list_ids` runs the list tool of the root it judges and says "no list" when that tool is absent. The walk's root has none; a real project's root always does, and run from another tree `refs.py` refuses anyway. There the draft's text appears. `refs.py` needs no change.

## Edges

- **Draft against build:** nothing missing. Four of five pages equal the draft byte for byte; `ROLES.md` also has `## Worker duties`, as the draft's own sentence orders. Every test of section 7 is written, row 9 weaker (F2). Added: a row for another run's file, which 2.3 asks.
- **A real new project** (164 shipped files plus `forge-words.yaml`): start 0; commit without the secret table refused, naming it; with the table the first commit passes; first dispatch `t-1KZK`; first card listed; the board's digest and snapshot read it. But `words.py check` is red from the start (240 lines), and `refs.py check` turns red at the first card (166 findings: stale rows of `measure/`, `L-` ids and paths of this repository in shipped pages). Neither comes from this node: records and strict check are N6 and N14, allow rows N8, page texts N9 to N12 (R11 of the frame). Until they land a new project's CI is red.
- **Starters:** `role_lines` gives nothing for all four roles, and the rule alone once one is written. No placeholder reaches a launch text; BOOT's stand in the start print, as drafted. `ROLES.md` says CLAUDE.md sends to Worker duties: true only after N10a.
- **Keys:** the written keys equal `project.KEYS`; `load` gives no problem; nothing is guessed: the secret table is a named path the run says is missing.
- **Two runs at once:** 60 forced races of 4: one exit 0, three exit 1, the data file always the winner's. Five rounds of 8 processes: one winner each.
- **A write that fails:** at each target exit 1, the written ones named, the next run refused with exactly those; wording F1.
- **Roots:** linked worktree refused with the main tree's command; no folder, a file: refused. A folder inside a repository and a bare repository are taken as given, as the plan review accepted; in a bare one no commit can follow.
- **Product names:** quote and backslash written and read back equal; line break, bidi mark, tab, zero-width and no-break space refused, nothing written.
- **journal.py, base and head:** 30 calls in three states of the file (sound, absent, cut): output, exits and the 14 lines equal, `ts` and root masked. My calls differ from the builder's 43; the result agrees.
- **The id**, largest known `t-41`: `first_task` 39, 40, 41, 42 give `t-42`; 43 gives `t-43`. Work list `t-50`: `t-51`. `forge-words.yaml` with `t-900`: `t-901` at home, `t-42` outside, with an `issued` line or without.
- **A broken file, work in flight:** dispatch, return, reject go on. Accept goes on with no branch `w/<task>`; with one it stops, "secret scan not judged ... nothing written", with the repair named, at base and head alike (4.4, N4). A new id is refused, no `prepare` line. `session_start.py` exits 0 and names the fault.
- **Late import:** `journal.py` alone in a folder loads and lists open tasks. `own_key` there raises `ModuleNotFoundError`, but only `issue` calls it, and only `dispatch.py` calls `issue`; no hook does.
- **Estimate:** 192 nonblank code lines against 168: `start_project.py` 160 for 135, `journal.py` 32 as drafted. No surplus function; the excess is refusals and docstrings. By `--numstat` the node has 232 test lines to 236 code, 235 to 236 with F1 and F2. The whole stack over local main has 893 to 771: the Lead's to weigh, N3 to N5 included.

## Standing questions

- Q1 fit to the spec: fit but F1. Q2 silent points: fit, unknown git is said and passed. Q3 seams: fit, `issue` keeps its signature. Q4: F3 has its twin.
- Tests (Q5): fit_with_fixes -- F1, F2; the other expected values come from the draft; no duplicate row; 24 rows in 15 s under load, 7.8 s alone.
- DUPLICATION AND CONSISTENCY (Q6): none found: grepped `create_empty`, `lexists`, `"xb"`, `linked_worktree`, `refusal_text`; all reused.
- CODE QUALITY (Q7): none found beyond F1; no function over 60 lines or 3 levels.
- Hygiene (Q8): no package file. Ratchets (Q9): none raised; three ties rows leave.
- Architecture (Q10): I2, I3, I4, I7 named and held. VARIETY: fit; no package line, an unknown key gets `[]` or null.
- Q11: none. One road (Q12): fit; the one fork is the data key `forge_home`.
- Factory node: n/a, nothing under `factory/`.
- otherwise: fit -- tried: a file outside the targets (untouched), a bare root, git's GIT_DIR of another tree (ignored), language `de`, an unknown key, an emoji name.

## Probes (`mutate_once.py`, clean clone, control green)

1. `journal.py::first_number`, the larger-of dropped: `outcome: killed` (3 rows).
2. `start_project.py::write`, another run's file passed over: `outcome: killed`.
3. `refs.py::has_record`, the list never read, on the walk: `outcome: survived` (F2); again after F2's text, to check that text: `outcome: killed`.

One call was refused before any mutant (`--test` without a row name): `outcome: invalid`. That makes one mutant run over the cap of three.

## Trail

Section 10 on the head: `test_start_project.py` 24 passed; `test_journal_dispatch.py` 102; `test_token_tools.py -k` 96; `test_writers_model.py` 50 (`nosession` green here, with FORGE_SESSION set); `test_home.py -k` 1; `test_dispatch_paths.py -k duties` 12; `ties.py --home` exit 0. After F1 and F2: 24 passed; `test_ties.py` with F3: 20 passed. Read: the draft, the diff, `project.py`, `ties.py` whole; `journal.py`, `refs.py`, `dispatch.py`, `words.py`, `worklist.py` in the parts named. The live journals hold no line of mine; the worktree is clean. Not checked: steps 3 and 4 of section 10 (the builder's own counts).
