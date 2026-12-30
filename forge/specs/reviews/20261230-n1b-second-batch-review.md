# Review of N1, second batch (rows F14 to F19, F23): t-11726QAK reads t-11723QAK

Diff: `1eae7817a..a71b38a87 -- forge` and `c4ac61963` on `w/t-11723QAK`, head `595e3d45e`. Statement: `forge/specs/20261230-retro-sweep-decisions.md`.

second batch of N1: fit_with_fixes -- 0 blockers, 5 small fixes before the merge, one of them a missing test row

- F14: fit_with_fixes -- printed last, only on a written `escalating:` reject; run as printed, the command is refused (finding 3)
- F15: fit -- the clause stands in `PRIORITY_RULE`, the one text every door prints; its test counts it once
- F16: fit -- printed for a critic only; it names its case (`on a plan or a spec`), code guesses nothing
- F17: fit_with_fixes -- the 40 accepts it takes off the list are all rightly taken off; a path to a file that does not exist also counts (finding 1)
- F18: fit -- 42 lines of `logs/retro` read by both patterns: 41 the same, 1 better
- F19: fit -- both clauses are printed to their role alone; `builder.md` and `critic.md` ask the same, so no role is ordered what it cannot do
- F23: fit_with_fixes -- the return is stored first, an unread file is `not judged`; the worktree road has no test row (finding 4), `absent` is said of files that hold the word inside a line (finding 5)
- commit c4ac61963: fit_with_fixes -- a promise that also says "last round" is still counted as `last round` (finding 2)

## Findings

**1. F17: a path is believed without a look at the disk. Fix before merge, not a blocker.** `forge/tools/calibration.py::names_verdict`, `VERDICT_PATH`.
Input: an accept note `no verdict yet, forge/specs/reviews/x-review.md is owed`, no such file. Output: critic input, the accept leaves the list. That is the wrong yes its docstring warns of; `https://<host>/reviews/1.html` counts too. The statement let a path count and asked for existence only of a bare name, and the test's first note names a file it never creates, so this is also a finding against the statement. Asking for existence costs nothing today: since 2026-12-16 all 40 named verdicts stand on disk, over all journals 50 of 50. In place of the function's body, with `VERDICT_PATH` removed:

```python
def names_verdict(root, text):
    """Does a word of an accept note name, by path or bare, an .md file that stands in one of VERDICT_DIRS. A wrong no lists the
    accept to be read by hand; a wrong yes would hide one. Not told apart: a plan's review or a Lead's walk kept in the same folder."""
    for word in re.split(r"[\s,;()\[\]<>`'\"=]+", text.replace(chr(92), "/")):
        word = re.sub(r"(#.*|:\d+)?[.:!?]*$", "", word)
        name = word.rsplit("/", 1)[-1]
        if name.endswith(".md") and ("/" not in word or "reviews/" in word) and any(
                os.path.isfile(os.path.join(root, d, name)) for d in VERDICT_DIRS):
            return True
    return False
```

Test `test_an_accept_naming_a_verdict_file_has_a_critic`: add the note `"forge/specs/reviews/gone.md is owed"`, add `("specs", "a.md")` to the files, `exist_ok=True` to `mkdir`, expect `2\n` and both `no critic: t-3 ` and `no critic: t-4 `; its comment says "a path or a bare name of a file standing in a reviews folder counts".

**2. The calibration's reading of a mark. Fix before merge, not a blocker.** `calibration.py::mark`. The new comment says "as journal.vet_reject reads a mark". It does not: the journal wants the mark at the start, `mark` looks for `last round` anywhere, and before `escalating:`. Input: a second reject `Escalating: after the last round`, no `escalated` line after it. Output: `last round`, so row 3 does not list the promise not kept, the very class of F14. A real note of that shape exists: t-10994AQF, `escalating: ... fourth and last round` (its fourth reject, `escalated` written, so no count is wrong today). Fix:

```python
    text = note(second).lstrip().lower()  # case and leading space as journal.vet_reject; older notes hold `last round` inside
    promised = journal.escalating(note(second))
    if text.startswith("converging"):
        return "converging"
    if "last round" in text and not promised:
        return "last round"
    if next_move(rows, second) == "escalated":
        return "escalated after"
    return "escalating:" if promised else "none"  # a promise with no `escalated` line after it
```

Test: the t-7 note becomes `" Escalating: after the last round"`; no expected value changes. Sibling in the same file: `trail` still reads `note(r).startswith("converging")`; make it `note(r).lstrip().lower().startswith("converging")` (0 of 718 rejects differ today).

**3. F14: the owed command is refused when copied. Fix before merge, not a blocker; against the statement, which gave this text.** `journal.py::OWED_LINE`. Run as printed with no `FORGE_SESSION`: `no session id: pass --session <id>`, exit 2; with `--session s1`: exit 0. The session is known at that place. Fix:

```python
OWED_LINE = 'owed: python -B forge/tools/journal.py --session %s --event escalated --task %s --note "<role>: <reason>"'
...
        print(OWED_LINE % (session, task))
```

Test: `owed = 'owed: python -B forge/tools/journal.py --session s1 --event escalated --task t-1 --note "<role>: <reason>"'`.

**4. F23: the worktree road is untested. Fix before merge, not a blocker.** `journal.py::memory_verdict`, `trees = [task_tree(root, task), root]`. Probe 1 cut it to `[root]` and the test stayed green. If the road broke, a draft in `w/<task>` would read as `not judged`, or as `absent` where an old copy stands in the root. Rows in `test_return_of_a_designer_says_the_memory_line`: add `monkeypatch` to its arguments, the row `("designer", ["t.md"], "x\n", "memory line: present")`, and before the call:

```python
    (tmp_path / "tree").mkdir()
    (tmp_path / "tree" / "t.md").write_text("Память: a\n", encoding="utf-8")
    monkeypatch.setattr(journal, "task_tree", lambda root, task: str(tmp_path / "tree"))
```

The other rows then also show the fall back to the root.

**5. F23: `absent` is false of a draft that holds the word inside a line. Fix before merge, not a blocker; against the statement.** Three designer drafts print `absent`: `20261225-forge-fixes-env-draft.md`, `20261225-forge-fixes-reprepare-draft.md` (both hold it in backticks in a sentence), `20261225-score-cells-spec.md` (`Memory line: Память: ...`). Row K20 counts only a line that opens with the word, so the test is right and the sentence says too much. Fix in `memory_verdict`:

```python
    return "absent in %s (no line opens with the word)" % ", ".join(paths)
```

The test compares the start of the line and stays; `forge/docs/journal.md`: "`absent in <file>` (no line opens with the word)".

replacement texts: 1 to 5 re-read. The code of 1, 2 and the rows of 1, 2, 4 were run from a scratch test file: green with the fixes; on the built code the rows of 1 and 2 are red; the row of 4 is red when `task_tree` gives the root. Inputs for 1: path, bare name, archive name, made-up name, missing path, Windows path with `:12`, path with `#F1`. 3 was run as a command in a scratch root; 5 was read only.

## The builder's number, checked

Builder: 112 to 73 since 2026-12-16. Mine on the main checkout, one accept later: 113 to 73, so 40 taken off. I read all 40 notes, not a sample. Every note names at least one file that stands in `forge/specs/reviews` and holds a verdict word. Of the 39 tasks 26 stand by id in the file named; the other 13 I matched by its title only. Two notes (t-11040EEQ, t-11054EEQ) also name a Lead's walk, beside a real verdict. None names a plan review alone. Condition: this checkout's journals, from 2026-12-16T00:00:00Z.

Of the 73 still listed several were read by a critic (t-10718LOQ `dash-trim-rereview.md`, t-11299CWD `reviews t-11304CWD`): a wrong no, only listed, as ordered.

## Q1 to Q12

- Q1 fit to the spec: fit_with_fixes -- 1, 5
- Q2 silent points: fit_with_fixes -- 1; otherwise the safe way (owns, else handoff, else `not judged`)
- Q3 seams: fit -- additive; `return_report` is the old block moved whole, the same order of prints, the new line after `acceptance_lines`
- Q4 class: fit_with_fixes -- `trail` in finding 2
- Q5 Tests: fit_with_fixes -- in words: the builder's check would have shown the claimed effect failing for F14 to F19 and for the root road of F23; not for the worktree road of F23 nor for a path to a missing file. Expected values come from the statement; one row per behaviour; no duplicate row; the new rows sit in existing files
- Q6 DUPLICATION AND CONSISTENCY: none found: grepped readers of `converging|last round`, `reviews`, `requests by role|txreq`, `Память` over `forge` and `measure`; `escalating()` and `MEMORY_WORD` are shared, not copied
- Q7 CODE QUALITY: fit -- highest complexity touched: `acceptances` 18, `write` 16, `memory_verdict` 13 (limit 20); no function over 60 lines added
- Q8 hygiene: fit -- all 11 files LF in the index and the tree, as before
- Q9 ratchets: fit -- no baseline row in the diff
- Q10 VARIETY: fit -- an unknown role, file or tree prints `not judged` or nothing; nothing refuses
- Q11 judgment into code: fit -- presence and counts only; which kind of task a critic has is left to the critic
- Q12 one road: fit -- the label `Память:` is the literal that stays (F6 of the standalone frame), now in one constant
- docs: fit -- the two paragraphs of `journal.md` are true of the code

class completeness: axes walked: case and leading space, path form (slash, backslash, anchor, line number, trailing dot), existence, absent/unread/old copy, role, a tooling reject, words after the last number. Neighbours: `trail`, `vet_reject`, `GIT_PAIR` (its other users unchanged), `measure/runs/20261208-calibration-1/journal_reading.py` (a kept record, not a tool).

Note for the Lead, no fix asked: since 2026-12-20, with drafts read from the main checkout, 32 of the 59 `absent` prints would fall on answers of story runs (`measure/runs/*/answers`), which owe no such line; `dispatch.py new` asks those tasks for it too.

## Requests

- The branch is not on origin and has no pull request (`git ls-remote`, `gh pr list`: empty), so no ratchet run exists to read. It needs its draft PR and a green run before the merge.
- The builder's red-before lines and `similar:` / `friction:` lines were not attached; I saw only the return note ("20 of them red on the old tools").

## Spot-checks

- F18: old and new pattern over 42 lines: `differ 1`, the file a7c9b3db: `binding)=25` became three whole keys. A line with commas (`a=1, b=2`) would now split worse; no stored line has one.
- F23 on 142 real designer tasks since 2026-12-20: 19 present, 59 absent, 64 not judged (mostly no stored header on this computer); no fault escaped. For this count the worktree lookup was replaced by the root.
- The store is read once in `return_report`; `memory_line` takes the entries it is given.

## Trail

Read: the whole diff, `c4ac61963`, the statement, `TESTING.md`, `docs/journal.md`, parts of `docs/roles.md`, `calibration.py`, `journal.py`, `retro.py`, the builder's header.
Run in the reviewed tree:
- `python -B -m pytest -q forge/tests/test_calibration.py forge/tests/test_retro_destructive.py` -> `49 passed in 6.88s`
- the journal, worklist and dispatch_paths files by `-k` -> `51 passed, 643 deselected in 13.59s`
- probe 1, `mutate_once.py --root <tree>`, `journal.py`, `trees = [root]`: control `5 passed`, `outcome: survived` (finding 4)
- probe 2, `journal.py`, `if unread:` to `if False:`: `1 failed, 4 passed`, `outcome: killed` (`absent in gone.md`)
- probe 3, `calibration.py`: `outcome: invalid` (the runner did not get the old text as it stands, though it stands once; cause not found); not repeated, the limit is three runs
- after the probes `git status --porcelain` prints nothing
Scratch scripts: `C:/Users/i_mas/AppData/Local/Temp/claude/s/067827330554/scratchpad/t-11726QAK-1`. No `journal.py` accept or reject was run.
