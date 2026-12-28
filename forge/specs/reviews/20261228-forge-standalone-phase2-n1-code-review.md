phase 2 N1: fit_with_fixes -- every bullet is built as written and the hook holds what it should; one fix before the merge (F1: four changed specs cut the start text), two small ones; no blocker

Subject: `git diff 0893fd0cc dc9c15fe2`, branch w/t-11378ZSB. Reviewer: critic, t-11379ZSB.

## Verdict per bullet

- two drives, `carrier_name`: fit -- seven tokens on roots `C:/repo`, `Z:/repo`, a network share and `C:/`: the repo-relative name inside, None outside, no exception
- `test_mutate_once.py`, OUTSIDE: fit -- `relpath` runs only in the row with the word, to a file beside the scratch tree
- fork F2, the moved rows: fit -- the union of ids is equal before and after, no id in both halves; two texts differ, each only in the name of the CI list (`ci:tlc`, and `tlc.py`, whose old text would be false now)
- carriers, field `writer`: fit_with_fixes -- F1
- `RELEASE_REF`: fit -- all six names of the dispatch refused without the line; `release` with it is the one state not pushed (F2 gives it a row)
- worktree rows: fit -- 60 whole, 61 cut to the last 60; `CUT` is 64, so `clip` takes nothing more off
- `ci.py check` and the start line in a scratch project: fit -- runs below
- otherwise (a general file that needs a moved one): fit -- none found; `size_ratchet.py::FORGE_MECH` keeps a pattern that matches nothing in a project, as spec section 11 says

## Findings

**F1. The dirty line has no cap, and now it lists folders. Fix before merge.** `forge/hooks/session_start.py::dirty_text`, the line `dirty = ", ".join(...)`. Before this branch the line was one constant. Now every changed file of `forge/specs` and `measure/runs` is printed. Start hook in a scratch clone of this repository, CAP 9500:

| changed specs | base | head | with the fix |
| --- | --- | --- | --- |
| 0 | 9320 | 9275, whole | 9275, whole |
| 3 | 9320 | 9443, whole | 9397, whole |
| 4 | 9320 | 9156: open list, work list, neighbours and the dirty line itself cut | 9397, whole |
| 90 | 9320 | 9156, the same cuts | 9398, whole |

The number four holds for that clone's text; another state moves it. A cap by `ROWS_MAX` (5) was tried and does not help: four names are already too many. Replace the line with:

```python
    # two names and a count: a carrier may be a folder, and four changed specs cut this line and the open list from the start text
    names = [clip(x[3:]) for x in out.splitlines()]
    dirty = ", ".join(names[:2]) + (", and %d more" % (len(names) - 2) if len(names) > 2 else "")
```

`test_start_tools.py::test_block6_unknowns_and_cut`, after the assert on `forge/new.md` (red without the fix, green with it):

```python
    [open(os.path.join(root, "forge", n), "w").write("x") for n in ("new2.md", "new3.md")]
    monkeypatch.setattr(snapshot, "carrier_rows", lambda r: ([{"carrier": "forge/new%s.md" % n, "writer": "hand"} for n in ("", 2, 3)], ""))
    assert "dirty hand files: forge/new.md, forge/new2.md, and 1 more" in out()
```

**F2. Two duplicate rows, one state missing, one receipt. Fix before merge.** `forge/tests/test_hooks.py`, `test_pre_push_steps`: `tags/v1` with and without the word already stands in the older row `(dict(remote=ok(None), ref="refs/tags/v1"), "release", False), (... msg=OW), None, True)`; branch `release` with the word stands nowhere. In the new row replace `"tags/v1"` by `"heads/release"`, and delete the older `(dict(remote=ok(None), ref="refs/heads/release"), "release", False), `.
`forge/tests/test_home.py`, `test_each_half_holds_its_own_rows`: delete the line `assert {"ci:tlc", "forge/tools/tlc.py"} <= set(ids) and ...  # phase 2 spec N1, fork F2`. It is a receipt of the move; the assert above it already reds on a project row whose file `project_files` does not cover, and `ci.py check` on a dropped built row.

**F3. The page lost its example and is silent on deletions. Fix before merge.** `forge/docs/README.md`. Not false, but a reader takes "begins with `v`" to hold `V1.0`, and it goes out; so does `git push origin --delete` of a held name (as before this branch). Replace the last two sentences of the paragraph with:

```
`forge/remote.json`, when the pushed commit carries no line `owner-word: «your words» YYYY-MM-DD`. A release under
another name, a tag `V1.0` for example, is not stopped, nor is the deletion of a tag or a branch. The check is that the
line is there, not who typed it.
```

replacement texts: F1, F2, F3 re-read; not re-read: none. F1 traced on 0, 1, 2, 3, 4 and 90 changed files; all three applied together in a scratch clone.

## Standing questions

- Q1 spec: fit. Q2 silent points: fit -- the builder's own state `not there` is never `none`.
- Q3 seams: fit -- `factory_build.py::is_release` reads the same pattern, so the CI check of binaries follows the new names; the Lead's text there is true.
- Q4 class: F1's surface is a list with no cap; the neighbouring lists of the start text (processes, worktrees, neighbours, branches, other repositories) are capped.
- Q5 tests: fit_with_fixes -- F2. Killing power below; expected values come from the spec. Volume after the fixes, by my count: 16 code, 16 test (estimate; the builder's count was 14 and 14).
- Q6 duplication: none found: `and %d more` grepped over hooks and tools; `session_start.py::listing` has the shape, but its cap of five does not fit F1.
- Q7 quality: none found: `dirty_text` stays under 60 lines and one level.
- Q8 line ends: fit -- LF before and after in the three files counted. Q9 ratchets: no ceiling raised.
- Q10 architecture, VARIETY: fit -- an unknown carrier is told and stops nothing.
- Q11 judgment in code: none. Q12 One road: fit -- no language, project or case branch; the names are one pattern with two readers.
- `ties` boundary: six lines, all `project_files +`: `forge/models/**`, `tlc.py`, `replay.py`, `test_writers_model.py`, `test_tlc.py`, `visual/**`; as fork F2 (a) and the spec say.

class completeness: axis 1 walked, every text naming a release ref: `pre-push`, `factory_build.py`, the page, `ci.yml` and the mechanism rows. The last two say when CI runs (`release`, `v*`), not what is held, and stay true.

## Spot-checks

Real hook, scratch clone, bare remote, `ci.py` replaced by exit 0:

- refused without the word: tags `v1`, `1.0`, `release-1.0`, `release`, `release/2.0`, `2026-12-28`; branches `release`, `release/1.0`, `release-1.0`; a forced move of `release-1.0`; a push of two refs with one held (neither went); an annotated tag with the word only in the tag; a tag of a blob (`cannot judge`)
- passed with it: tags `v1`, `1.0`, `release-1.0`; branches `release/1.0`, `release-1.0`
- passed without it: `w/x`, `claude/x`, `released`, `releases/1.0`, `release_1.0`, `v1.0` and `1.0` as branches, tags `x1`, `V1.0`, `archive/t-1`; deletions of tag `1.0` and branch `release/1.0`
- `local/` branch and tag: their own refusal
- the project's usual pushes: no ref of this repository has a name held now; merged names such as `w/release-110` begin with `w/` and pass

`dirty_text` in a started project: absent folder, deleted tracked file, deleted tracked folder, glob -> `unknown -- not there`; absent path with a space -> `carrier is no path`; present folder with a space, dirty folder, file deleted inside a folder -> named; path outside or empty -> `unknown (git exit 128)`; clean or empty folder -> `none`. A folder git ignores reads `none`, as before; `git check-ignore` names none of the three hand carriers here.

Started project from the general half: 132 files, none of the moved ones; the eight checks exit 0; start hook: `dirty hand files: unknown -- not there: forge/specs`.

## Trail

- probe, control in the same clone: `46 passed`
- probe: `path[-60:]` -> `path[-59:]`, `test_session_start_worktrees`: `outcome: killed`
- probe: `if notes:` -> `if prose:`, `test_block6_unknowns_and_cut`: `outcome: killed`
- probe: `RELEASE_REF` in `pre-push`: `outcome: invalid` (the runner takes `.py` targets only); the pushes above answer instead
- replacement texts applied: `test_pre_push_steps`, `test_start_tools.py`, `test_each_half_holds_its_own_rows` green but for my first draft of the F1 row, rewritten and then `1 passed`; the same row with the fix out: `1 failed`
- `ties.py --home --base 0893fd0cc` exit 0; `size_ratchet.py --base 0893fd0cc` read, no red line
- CI run 52281817653 at dc9c15fe2: success, `all-green` and `tlc` pass
- read: spec sections 6, 9, 10 (N1), 11, 12; `pre-push`; `session_start.py` (dirty_text, sweep_row, render, fit, listing); the whole diff but the work list; the reviewed worktree stayed clean
