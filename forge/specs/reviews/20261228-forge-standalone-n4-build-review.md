# Build review of node N4, the hooks (t-11332ZSB, L-705ZSB)

N4 build, cards A (t-11321ZSB) and B (t-11324ZSB), 4b80811e6 over ffe9e2d28: fit_with_fixes -- every cell of section 6 holds in a run, no secret and no protected write passes beyond the draft; F1-F6 belong to this round, none blocks the merge
failure_class: none (no blocker); F1 and F2 would be `spec`: the draft trusted a guard that does not cover them
class completeness: twins walked (one reader, `project_keys`; codex_hook.py -> F2); neighbours walked: project.py absent, unparsable, raising; paths Cyrillic, long, with a backslash

## Findings

**F1. Not blocking. `session_start.py:209`: a `project.py` that does not parse takes the whole start print away.**
Draft 5.2: "both lines say `not judged` ...; the start goes on". Run with `project.py` = `def (`, and with a module that raises on import: 117 and 86 bytes in all, `session_start not checked: invalid syntax ...`; no BOOT, no facts. `harness_text` loads `ratchets.py`, which imports `project.py`, and its `except` does not name `SyntaxError`. The base prints the same, so it is no regression. The builder's row replaces only the direct import, so it cannot see this. Replace lines 209-210:
```python
    except Exception:  # the start never fails: ratchets.py imports project.py, which may not even parse
        return "harness ?"
```
After it: 9116 and 9054 bytes, both lines `not judged`. Test, `test_start_cloud.py:84-86` (red before: `SyntaxError: broken`; green after):
```python
    for d in ("me/.claude", "me/forge/hooks"):
        (tmp_path / d).mkdir()
    (tmp_path / "me/.claude/settings.json").write_text("{}", encoding="utf-8")
    load = sst.HIO.tool_module
    def broken(name):  # project.py does not parse: ratchets.py, which imports it, falls with it
        if name in ("project", "ratchets"):
            raise SyntaxError("broken")
        return load(name)
    monkeypatch.setattr(sst.HIO, "tool_module", broken)
    assert seen() == [w + "forge/tools/project.py: broken" for w in lost]
```

**F2. Not blocking. `foreign_write.py:667`: on Codex a broken `project.py` now also switches the budget off.**
`codex_hook.body` calls `foreign_write.body`, then `budget.body`. With `project.py` = `def (` and an `apply_patch`: base, budget ran 1; head, the error leaves `body`, budget ran 0. The draft (3.1) leaves this to the guard, but on Codex one guard holds two hooks. Replace line 667:
```python
    try:
        values, faults, note = HIO.project_keys(root, ("protected_roots",))
    except Exception as exc:  # project.py itself fails: said, and codex_hook.py goes on to the budget
        return [], "forge/tools/project.py: %r" % exc, ""
```
After it: budget ran 1, unparsable and absent alike; the call still passes with one line. Lost: the `hook_failed` journal line, as for a broken key today. Test, after line 610 of `test_hooks.py` (red before: `ZeroDivisionError`; it uses the row's `monkeypatch`, unused today):
```python
    monkeypatch.setattr(fw.HIO, "project_keys", lambda *a: 1 / 0)  # project.py itself fails: said, never raised to codex_hook.py
    assert fw.body(pay("Write", file_path=P + "/a"), "", root) == 0 and "not checked: forge/tools/project.py" in capsys.readouterr().err
```

**F3. Not blocking. Row B4 is owed, and costs no line.** Probe 2 dropped the project's page from `rules_text`: survived. N9's page reaches the role only through this line. The cap test already writes the page and never looks for it. `test_home.py:172`, after `.startswith("re-read now, whole")` insert: ` and out.endswith(", forge/project/COORDINATOR.md")`.

**F4. Not blocking. The note's place after the verdict (draft 3.2, 3.3) has no row.** Probe 3 put the note first: survived. With a long unknown key accept's 300 characters then lose the table's path; as built they keep it (both orders cut and compared). `test_journal_dispatch.py:124`, replace the line by:
```python
    changes = {"key null": {"secret_patterns": None}, "other key": {"oven": 1}, "table absent": {"oven" * 40: 1, "mill": 1},  # a long note
```

**F5. Not blocking. `test_home.py:157`** says the cap test "reads the real checkout through the start text"; it no longer does. Replace the comment by: `# expected from: L-462WAS (the cloud block inside CAP); reads the real hooks, .claude/settings.json and project.json, copied into a checkout of its own, and forge/budgets.json`

**F6. Not blocking. `forge/mechanisms.json`, two rows this branch edits:** `session_start.py` says 831 nonblank lines, `grep -c .` at head gives 863; `foreign_write.py` says 497, the file has 783 (786 with F2). Both were old before the branch. Write 863 and 786. The 218 of `secret_scan.py` is right.

replacement texts: F1-F6 re-read; not re-read: none. F1-F4 applied together in a scratch clone: the four changed tests green; `test_hooks.py -k "codex_hook or foreign or harness or journal_refuse or session_start"` 101 passed; `ties.py --home` and `suppress_ratchet.py` exit 0. Inputs traced: project.py unparsable, raising on import, absent, sound; one unknown key.

## Seam and class notes

- The neighbour's part of `foreign_write.py` (L-642XKW) is whole: against the base the file differs in six hunks, all N4's.
- On Codex a patch of three files prints the note three times: one call of `body` per file, as "not checked" always did. No fix asked.
- `check_row` and `check_decode` take `bad` as an argument: allowed by draft 3.2. `KIND_DOORS` in one place is better than two copies.

## Edges, each by a run

Scratch repositories, real `git commit` and `git push` to a bare remote, the head's hooks.
- **Table of section 6.** `foreign_write.py`: 25 states of the file, five calls each. Scanner: 25 states by commit, CI row, `secret_gate`, push and branch delete, with a clean file and with a token. Clearance: 23 states, four paths. Start: 31 states. Every cell as written. The File cells of clearance cannot be reached by a push, since the scan step refuses first; there only A1's direct call answers. Accept was run as `journal.secret_gate`, not as the command.
- **The scanner still refuses the same.** 13 texts and 8 file names, each text also under a Cyrillic folder, including the name of the AWS secret key variable: base and head print the same 17 lines, exit 1, for `--staged`, `--range` and `--unpushed`; the accept gate the same text; commit and push refused at both; no value shown. A token beside an unknown key or an old schema is refused too.
- **Broken file, protected write.** File or key faults pass with one line, `[]` silently, as the draft says; one bad root makes the key faulty; a backslash root is refused rightly.
- **Doors by kind, followed by hand.** Key, table absent, table moved, clearance: refusal, the door's step, then 0. Unparsable `project.py`: refused, door "stop and tell the owner".
- **Old branch, own commit, staged file; the same detached:** commit 1; `git merge main` 2; then the door: checkout 0, commit 0, merge 0, a planted token refused, push 0.
- **Clearance.** `null` passes; `measurements/`, `Measure2/`, `x/measure/` pass; deletion only passes; added and deleted within one range is held; a new branch is held; a plain file named `measure` passes, as at the base.
- **300 characters of accept.** Key and file stand whole for `null`, a 250-character path half Cyrillic, a row fault beside two unknown keys, a 3,000-character value.
- **Main-checkout rule and pane road:** exit 2 in all 25 states. A Write of the data file: 0 in all 25.
- **Start print, one clone:** only 5.3's two lines, the snapshot's age, and `set` -> `ok` (the first run sets hooksPath). Cloud: the two lines alone.
- **Cap:** boot page at 6104, cloud host, seven neighbours, the project's page: 9499 of 9500 sound; 9296 absent; 9464 not JSON; both keys bad with long values, 9072 at level 6.
- **A hook raising:** F1, F2; `project.py` absent: both lines `not judged`, the start goes on.
- **The project's page** is printed when it stands; its row: F3.
- **Expected values** change only as 7.2 says; besides, one fixture folder is renamed (`bakery-repo`), with no expected value.
- **Volume:** 178 code lines added; test lines 226 added, 74 removed, so 152 beyond those replaced in place (fork 4). With F1-F4: 181 against 161. B5 is not owed: the cap test reads the real `other_repos`.
- **Time**, medians here, 14 pairs (push 7): with no bytecode `foreign_write.py` +16 ms (over the draft's 10), scanner +4, push within noise; with bytecode +7, +4, +8. **A cheap cure exists, outside these cards:** the hooks run with `-B` but still read a cached `.pyc`, and the main checkout holds none for `project.py`. After `python -m compileall -q forge/hooks forge/tools` a write call costs 94 ms, not 231, and a push 1441, not 2265. Proposed node, id and executor from the Lead: the start hook or the landing step compiles these two folders. Nothing inside `project.py` is worth cutting: import 4-7 ms, reading 1.3 ms.

## Verdict lines

- Q1 fit to the spec: fit_with_fixes -- F1; the rest as written
- Q2 silent points: fit -- no kind means `git` and refuses; no note without a payload hides nothing, since the next call prints it
- Q3 seams: fit -- the merge kept the neighbour's lines
- Q4 class completeness: fit_with_fixes -- F2 is the twin
- Q5 tests: fit_with_fixes -- F1, F3, F4; no duplicate row; nothing to cut
- Q6 DUPLICATION AND CONSISTENCY: none found: `project.json`, `load_roots`, `protected-roots`, `ss.TABLE`, `ss.DOOR` grepped over the tree; control: `owner-words.yaml` and the frozen T10 answer
- Q7 CODE QUALITY: fit_with_fixes -- F5, F6; no function over 60 lines added
- Q8 hygiene: fit -- no package file; no line-ending change
- Q9 ratchets: fit -- 21 ties rows leave, none added or raised; the last two rows of `test_token_tools.py` are not N4's
- Q10 architecture: fit_with_fixes -- I2, I3, I4 hold; I7 not for F1
- VARIETY: fit -- an unknown key or an old schema prints one line and stops nothing
- Q11 judgment in code: fit -- none moved
- Q12 one road: fit -- values come by key; no project name left in the six files (`ties.py --home` exit 0)
- node answers: fit -- `project differs:`, `free agent:` stand; the git hooks ran with no harness
- otherwise: fit_with_fixes -- tried: a Cyrillic unknown key, a data file that is a folder, a BOM, seven long repositories, a project.py that does not parse (F1, F2)

## Trail

- probe 1, by hand and in memory, since `mutate_once.py` takes only `.py` targets (its run on `git/pre-push`: `outcome: invalid`): `step_clearance` passes on a key fault. Control 12 passed; mutant 9 failed, `assert (None == 'key')`: killed.
- probe 2, `mutate_once.py`, `session_start.py`, `tail = ""`, the cap test: control passed, `outcome: survived` (F3).
- probe 3, `mutate_once.py`, `secret_scan.py::main`, note before the verdict, `test_accept_scans...`: control passed, `outcome: survived` (F4).
- Narrow commands on a clone of the head: `test_hooks.py` whole 415 passed, 1 failed (the known drive-case row), 558 s; accept_scans 8; irreversible and home 24; `test_token_tools.py` 261; start files 36; home `cap` 1; `ties.py --home` exit 0; scanner over `origin/main..HEAD` exit 0; `size_ratchet.py`, `words.py`, `refs.py` and `project.py check` printed no red. The `-k` subsets of `test_hooks.py` are inside the whole run.
- Not seen: CI. `gh` shows no run and no pull request for the branch, so lint, dead-code, clone and complexity are unjudged; a draft pull request is needed. The builders' reports were not attached either.
- Read: the draft and the plan review whole; the full diff; `project.py`; parts of `_io.py`, `codex_hook.py`, `journal.py::secret_gate`.
- Scratch: `scratchpad/t-11332ZSB-1` (`matrix.py`, `door.py`, `parity.py`, `misc.py`, `sp.py`, `sp2.py`, `cap.py`, `tm.py`, `cdx.py`, `fix.py`, `out-*.txt`). My first scanner matrix kept an old commit between rows and was run again for the Key, Table and other-key rows. The reviewed worktree: status empty, head unchanged.
