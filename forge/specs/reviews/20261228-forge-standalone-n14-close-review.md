# Plan review of N14, the close of phase 1 (t-11354ZSB, critic)

Reviewed: `forge/specs/20261228-forge-standalone-n14-close-spec.md`. Built in scratch clones from fc63e7f8a (N1 to N11).

n14-close-spec: blocker -- F1 and F2; the rest of the draft was built and holds
failure_class: spec

CI row for the separation before phase 2: **not needed**, under the condition in F4.

## Findings

**F1, blocks. Section 7: deleting the baseline makes a new tie easier to hide than today.** After the deletion the base holds no `ties.json`, so a file put back counts as `born` and its rows are not judged. Run: "the factory" added to `forge/siblings.md`, then `ties.py --home --update --record D-162ZSB`, commit, `ties.py --home --base <N14>`: exit 0, no `ratchet-raise` line asked. Before N14 the same row was red without the line. D-162ZSB says such a file is red. Surface: `ratchets.py::base_doc`, born; the other list tools keep their file. Fix, in `ties.py::run`, after the call of `boundary`:

```python
    if base and "--update" not in rest and os.path.lexists(os.path.join(root, SPEC.rel)):
        if ratchets.base_doc(root, base, SPEC.rel, lambda line: None) is None:
            print(ratchets.finding(SPEC.rel, "the baseline is closed, none is born again (door: remove it; say the line without the name)"))
            return 1
```

Line 2 of `ties.py` becomes false too: `"""Ties check: a general file that names its project is red; the baseline of names held before is closed.` Owns gain `ties.py`, `test_ties.py`. Row: record a tie, `--base HEAD`: exit 1, "none is born again".

**F2, blocks the claim "a new project is green". Sections 2 and 9 try a project with no card only.** With its first own card (`### B1 one` in `forge/specs/`), `refs.py check` gives 9 reds in shipped pages: `B9` in `.claude/skills/session-retro/SKILL.md` and `forge/calibration.md`. It is a calibration row, read as a card id. Frame question Q2 closed this for card lines of code, not for pages. An `allow` row would be stale at home. Fix in `refs.py`, already owned:

```python
def shipped(own, rel):
    """Outside the home, a file of the forge: a card id there is another project's history."""
    return not own["forge_home"] and project.covers(ties.GENERAL, rel) and words.general(rel, own)
```

`owes_card` returns `not shipped(own, rel) and project.covers(...)`; `scan_findings` takes `own` and drops the hits of kind `card` where `shipped(own, rel)`. Row in `test_refs_states`: `CARD`, a scan of `forge/*.md`, `forge/x.md` with `B99`: 0. The DoD's scratch project gets one card and runs `refs.py check` again.

**F3, not blocking. Section 6: a branch from before N6 is missing.** `w/story-road` (28.12) is one. If it adds a record and merges main in one step, the driver of its own tree runs and refuses: "W-880CWD: present at the base, gone on theirs". In two steps the registry merges cleanly. Add the row: `a branch from before N6 that adds a record | refused by its own older driver; first git merge 2e21bc6ad, then main`. Today the branch does not touch the registry.

**F4, not blocking. F1(a) of section 10 has no carrier.** I found no line in the goal document or card L-705ZSB that gives phase 2 this check. Until then an import escapes: a tracked general test with `import carry` left `ties`, `project`, `words`, `size` and `ci.py check` at 0 (control: `factory` in a test page, red). The damage is bounded, since nothing ships before phase 2. Write on L-705ZSB: `phase 2: the CI of the release tree collects and runs forge/tests with no project file beside them, runs start_project.py, then the eight commands of N14 section 2`. If phase 2 is put off, copying and collecting took 5.7 s here: a row of `test_home.py`, not a CI job.

**F5, not blocking. The counts are of an older base.** At fc63e7f8a 114 records move (tracked files, closure included), not 118; sizes 131,801 and 984,620. Eight have the scope `factory`, not two: W-305, W-421HOU, W-431HOU, W-628LOQ, W-789CWD, W-794CWD, W-830CWD, W-860CWD. Six are cited by no general file and come through the closure. Give the Architect the list of the real run.

**F6, not blocking. Section 6, last row: "promoted before the commit" stands on no page the Lead reads.** `promote` refuses in a worktree, and the branch needs main merged in. Add to `forge/project/COORDINATOR.md` (owns): `- A record that a general file cites stands in forge/forge-words.yaml: after words.py add, run words.py promote <id> in the main checkout, commit both registries, and merge that commit into the branch that cites it.`

**F7, not blocking. Small gaps, all in owned files.**
- `test_project.py::test_check_lists_every_fault_and_lost_path` expects "24 keys"; it becomes 25.
- `refs.py`, a set but unreadable plan: today's text names no path. Use `"plan page %s unreadable: cannot judge `plan %s` in %s" % (ctx.plan, m.group(1), rel)`.
- The DoD asks "green" of `test_home.py`, which has 15 known `foreign_cwd` errors here; name them.
- At home with `plan_page` null, `refs.py` is red by the stale allow row `plan 0.37`, not a note. Say so in section 3.

## Verdict lines

- Q1 fit: fit_with_fixes -- F1, F7; section 3's table reproduced otherwise.
- Q2 silent points: fit -- `legacy` builds a context with no plan page; it keeps only `line` and `card`, so nothing is lost.
- Q3 seams: fit_with_fixes -- owns gain `ties.py`, `test_ties.py`, `forge/project/COORDINATOR.md`.
- Q4 class completeness: axis 1 walked. Plan path: `words.py`, `refs.py`, `README.md`, and `check_coverage.py`, a project file with its own glob (stays). Registries by path: `memory.py`, `board/answers.py`, `check_coverage.py`, `landing.py`, `refs.py`, `worklist.py`, `journal.py`, `ratchets.py` read both.
- Q5 tests: fit_with_fixes -- rows of F1 and F2; both fail without the fix, pass with it.
- Q6 duplication: none found: grep of `plan_key_ok`, `STRICT`.
- Q7 quality: fit; `clone`, `lint`, `vulture`: 0.
- Q9 ratchets: two lines, `clear` and `basis`, exactly as section 7 says; D-162ZSB is live.
- Q10 architecture, VARIETY: fit -- null is said, a broken path cannot judge, no silent default.
- Q12 one road: fit -- a nullable key replaces a constant.
- otherwise: null, absent, folder, outside path, wrong type, own plan, first card (F2), reborn file (F1), branch before N6 (F3).
- Volume (estimate): about 28 test lines against about 38 of code, fixes included; it fits.

## Spot-checks

- Move, then `words`, `refs`, `carry`, `landing`, `worklist` and `ci.py --local`: no red.
- Trial merges, 945 and 114 records, none in both: main into an old branch, the old branch into main, a rebase.
- `ties.py`, nothing left to find: 0 at the closing commit and at the next change; a new tie: 1. It never says "cannot judge".
- New project from 175 files: eight commands 0, 2,943 tests collected.
- Touched tests: 1403 passed on the draft. Four `test_token_tools.py` rows fail at the base too; two more were my fixture, one is F7; all three then passed.

replacement texts: F1, F2, F7 (`refs.py` message) run; F3, F4, F6 re-read; not re-read: none
probe: none -- a plan gate; the two proposed rows were run with and without their fixes
Not run: the CI-only jobs, the full test set.

Trail: the draft; frame parts 1 and 2 in part; `words.py`, `project.py`, `ties.py`, `start_project.py` whole; `refs.py`, `ratchets.py`, `worklist.py` in part. Clones: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11354ZSB-1` (`c2` holds the draft with the fixes).
