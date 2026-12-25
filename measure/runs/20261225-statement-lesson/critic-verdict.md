# Verdict t-11049BVJ: plan gate on statement-attempt1.md

Tree judged: `/home/user/wt-r4/pr226` at edba67b7. "Rules" below are the numbered rules 1-7 of the statement.

statement-attempt1.md: blocker -- failure_class: spec. It orders a second, wrong reader of `.gitattributes` beside `landing.py::merge_drivers`, which already asks git (F1, F2); its rules contradict its own first test row (F3); the caller's line is not specified (F4).

Lines per question:

- fit to the dispatch form: blocker -- no language model, invariant or error direction, no differential run (F2); no header lines (F6)
- DUPLICATION AND CONSISTENCY: blocker -- `forge/tools/landing.py::merge_drivers` (F1)
- edges, both worlds: blocker -- F2, F3, F4
- premises: fit_with_fixes -- the need's cause holds; "turns conflicting as soon as" overstates its source, and no premise mentions the existing function (F1, F7)
- readers: fit_with_fixes -- not answered in the statement; I found one runner, the `landing` row of `forge/ci-jobs.json` (F4)
- tests: blocker -- the six rows let the wrong matcher pass, and the DoD is green today with none of them (F5)
- CODE QUALITY: none found beyond F1 (no code yet; read: the seven rules and all of landing.py)
- one road: fit -- no language, project or case is excluded from a shared mechanism; the node is forge-only
- factory node: n/a -- nothing under `factory/` is touched
- otherwise: blocker -- cases tried: attribute forms (`merge` bare, `binary`, a macro) go wrong, F2; pattern forms (no slash, leading `/`, `**/`) go wrong, F2; a git failure or bad head has no stated answer, F4
- architecture, VARIETY: fit_with_fixes -- a second reader of one format (F1); an unread form silently becomes "no driver" (F2); whether the new line can stop the landing check is unsaid (F4)
- class completeness: surface = the `.gitattributes` text as input. Walked: pattern forms, whitespace, quoting, encoding, line ends, macros, attribute states, later-line order, nested files, built-in values
- replacement texts: F1-F7 fixes re-read; not re-read: none
- probe: none -- plan gate, no diff

## Findings

**F1 (blocks). The function exists.** `forge/tools/landing.py::merge_drivers(root, head, paths)` returns `{path: driver name}` through `git check-attr -z --stdin --source=<head> merge`; `kept` calls it. Run on this tree with the paths of rows 1-4 it returns `{'forge/worklist.yaml': 'forge-store', 'forge/owner-words.yaml': 'forge-store'}`, exactly what those rows expect. The proposed `driver_paths` would be a second reader of one format in one file, and the two would disagree (F2).
Fix: drop `driver_paths` and rules 1-7. The node becomes a call of `merge_drivers` on the branch's changed paths, plus the printed line.

**F2 (blocks). The matching rules are not git's.** Dispatch form requires, for code reading a language it does not own, a model of that language, an invariant with its allowed error direction, and a comparison with the owning program from round one. The statement has none. I ran rules 1-7 literally against `git check-attr` (git 2.43.0):

| attributes text | path | git | rules 1-7 |
|---|---|---|---|
| `a.yaml merge=s` | `forge/a.yaml` | s | no entry |
| `/a.yaml merge=s` | `a.yaml` | s | no entry |
| `**/a.yaml merge=s` | `a.yaml` | s | no entry |
| `forge/**/a.yaml merge=s` | `forge/a.yaml` | s | no entry |
| `forge/*.yaml merge=s` | `forge/sub/a.yaml` | none | s |
| `a.txt<TAB>merge=s` | `a.txt` | s | no entry |
| `"a b.txt" merge=s` | `a b.txt` | s | no entry |
| `[attr]st merge=s`, then `a.txt st` | `a.txt` | s | no entry |
| `a.txt merge=s`, then `a.txt binary` | `a.txt` | unset | s |
| `a.txt merge=s`, then `a.txt merge` | `a.txt` | set (built-in) | s |

Errors go both ways; "no entry" is the harmful one, since the file goes unnamed. Three more defects of the same class:
- One text cannot hold the answer. With `sub/a.txt merge=s` in the root file and `a.txt -merge` in `sub/.gitattributes`, git says unset. This tree tracks nested files (`factory/.gitattributes`, `forge/specs/.gitattributes`); none sets `merge` today.
- Rule 5 returns `union`, `text` and `binary` as drivers. They are git built-ins, not drivers "set only in a local git config"; `landing.py::BUILT_IN` excludes them.
- Rule 4 adds nothing definite: under rule 3 a single `*` already crosses directories, and `fnmatch` gives `**` no meaning of its own.

Fix: F1's; git is then the reader and no model is needed. Adding rules for the ten rows would only repeat the defect.

**F3 (blocks). Rule 7 contradicts test row 1.** "Of two matching lines the later one decides." In this repository's file, `forge/worklist.yaml merge=forge-store` is followed by `* -text`, which also matches. Read as written, the later line decides and carries no driver, so the result is no entry; rows 1 and 2 expect `forge-store`. Git decides per attribute, which the statement never says.
Fix: goes away with F1.

**F4 (blocks). The caller's line is promised but not specified.** The header says "and its caller's line"; the body never returns to it. A builder must guess:
- which paths: changed since the merge base or all of head's; whether a deleted path counts;
- which revision the attributes are read at (`kept` reads head);
- the text, and whether the exit code changes. If it turned red, every branch that edits `forge/worklist.yaml` would fail the `landing` CI job, though that edit is ordinary work;
- how it sits beside the existing `landing: note, <path> kept one side ...` line, when both name one path;
- who runs it "before the pull request is opened". The runner I found is the `landing` row of `forge/ci-jobs.json`; by the critic rules a push alone runs no CI, so the line would first appear after the opening.

Fix: state it. Recommended: the paths of `git diff --no-renames --name-only -z <merge base> <head>`, as `markers` takes them; attributes at head; one `landing: note, ...` line per path; exit code unchanged by the note; a git failure stays "cannot judge", exit 2. Name the step that runs the tool before the opening, or change the Need to "on the pull request".

**F5 (blocks). The tests and DoD do not show the claimed effect.**
- No row holds a slashless pattern against a nested path, a `**`, a tab, a macro or a built-in, so a function wrong on every row of F2 passes all six.
- No row runs the tool and reads the printed line, so an uncalled function passes.
- `test_landing.py` passes today (24 passed) without the change; the DoD does not say the new rows must be red before it.
- Rows 1-4 read the live `.gitattributes`, so an unrelated edit there can break them.

Fix: rows at the tool's door, in the temp git world of `test_landing.py`: a branch changing a path with a driver prints the note, exit 0; one changing a path with none prints no note; a driver path unchanged by the branch is not named; a `merge=union` path is not named. State that the first row is red before the change.

**F6 (blocks the launch). No dispatch header.** A grep for `task: role: caps: given: owns: non-goals: handoff: edges: DoD: siblings: test: carry: duties:` at line start gives 0 hits (control: 5 `#` headings found). Missing `owns` and `non-goals` matter most: nothing says whether the module docstring, `forge/mechanisms.json` or `forge/CLOUD.md` may be edited.
Fix: issue it through `dispatch.py new`, with `owns` naming `forge/tools/landing.py` and `forge/tests/test_landing.py`, and the edges of F4 inline.

**F7 (fix before launch, not blocking alone). The Need overstates its source.** It says such a pull request "turns conflicting as soon as `main` moves it"; `forge/CLOUD.md` says it "can turn conflicting".
Fix: write "can turn conflicting once `main` changes the same file".

## Seam and class notes

- `merge_drivers` is shared with `kept`: the new use should call it unchanged. It already returns `{}` for no paths and raises `Refuse` on a git error.
- Printing the note leaves `judge`'s four judgments alone. The module docstring describes the output, so it needs one sentence.

## Spot-checks

- "GitHub cannot merge these files, their driver is local": confirmed as what `forge/CLOUD.md` (Work list and pull requests) says; not measured on GitHub.
- Rows 1-4: `git check-attr merge` gives forge-store, forge-store, unspecified, unspecified. The expected values are right; the rules are not.
- Rows 5-6: rules and git agree.

## Trail

- Read whole: the statement; `landing.py`; the root `.gitattributes`; COORDINATOR.md section Dispatch form. In part: `test_landing.py` 165-239; grep hits in `forge/CLOUD.md`, `forge/ci-jobs.json`, `forge/mechanisms.json`.
- Not opened: `reject-attempt1.txt` in the statement's folder, to keep this verdict independent.
- Differential run: `python -B /tmp/claude-0/s/382749249781/scratchpad/t-11049BVJ-1/diff.py`, 32 cases, rules 1-7 against `git check-attr -z merge`. F2 lists the differing cases that matter; others were a leading space, a BOM and an escaped `#`. The nested case ran in a separate scratch repository: `sub/a.txt: merge: unset`, `sub/b.txt: merge: n`.
- `python -B -m pytest forge/tests/test_landing.py -q -p no:cacheprovider` in pr226: `24 passed in 3.03s`.
- Readers: `git grep` for `landing.` over `*.py *.yml *.json` and three forge documents: ci-jobs.json, mechanisms.json, two test files, and one comment in a measuring script.
- Needed beyond the manifest: `forge/tests/test_landing.py`, `forge/CLOUD.md`, `forge/ci-jobs.json`.
