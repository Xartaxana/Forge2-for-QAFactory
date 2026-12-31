# Review t-11791THK: file lists, rename, refs hint (6960bfa02)

## Verdicts
- L-703DJU (link loop, c01f35323): fit_with_fixes -- the walk is right; install.py now ends in a traceback (F1), project.py check refuses a tree it judged green (F2)
- L-755QAK (rename retry, 3abc8b136): fit -- one rename, five tries, refusal text unchanged
- L-756EIN (refs hint, 5bb09c14): fit_with_fixes -- an unreadable stderr turns a saved write into exit 1 (F3); the take hint is untested (F4)
- Tests: fit_with_fixes -- the builders' checks would have shown each claimed effect failing (words below); rows owed in F1 to F4
- DUPLICATION AND CONSISTENCY (Q6): none found that blocks: grep of os.rename, os.replace, shutil.move under forge/tools (control: move_in hit). words.replace_file and memory.write_atomic also retry, but they replace one file, with other cleanup. The refs check is split, not copied
- CODE QUALITY (Q7): none found: read every changed function; none over 60 lines or 3 nesting levels, no dead branch
- One road (Q12): fit -- project.no_loop is the one loop check, record_hints uses the parts of check
- Judgment moved into code (Q11): none -- the hint is advice, the loop check judges shape
- Seams (Q3): fit -- additive and local. Ratchet rows (Q9): none in the diff. CRLF (Q8): no product file
- factory/ and Go role rules, frame invariants (Q10): n/a, no such code in the diff
- class completeness: axis 1 walked: every caller of the three readers. Neighbours walked: one link, two links, mutual links, links out of the tree, unlistable folders (modes 000, 444, 111), depth 990, chains of over 40 links. Left: N1

## Findings and fixes
No finding blocks the merge by itself; F1 to F4 are to be fixed before it.

F1. forge/tools/install.py, main(), `except Cannot as exc:` (line 1005). Blocks: no, fix before merge.
Input: a project with a byte row over `s/**` and one link `s/l -> ..`. Run: `ratchets.Refuse` traceback from ceiling_notes. On main the same input gave exit 0 and a plan, with a false size (1286120 of 7). So for one link this is a regression, not only "before: a hang". Nothing is written. No shipped byte row uses `**` today; a project's own row can.
The refusal also lacks the `; door: ` that every install refusal carries (test_refused asserts it), so the builder's text alone would fail a row there.
Replacement, install.py:
```python
    except (Cannot, ratchets.Refuse) as exc:  # Refuse: ceiling_notes met a link loop under a budget path
        lines, code, todo = [str(exc)], 2, None
```
Replacement, project.py `_descend` (line 547), the message:
```python
            raise Loop("%s: a link loop: it leads back into a folder on its own path; door: remove the link, or name narrower paths"
```
Row in REFUSED of forge/tests/test_install.py, plus `import pathlib`:
```python
    # L-703DJU: a link loop under a byte row's `**` is exit 2 with its door, never a traceback
    ("budget-link-loop", both(edit("p", "s/f", OLD), lambda w: helpers.symlink_to(pathlib.Path(w["p"], "s", "l"), "..", target_is_directory=True),
                              committed("forge/budgets.json", b'{"rows": {"r": {"unit": "bytes", "paths": ["s/**"], "ceiling": 7}}}')), 2, "s/l: a link loop"),
```
Run on a copy: red without the except line, green with it.

F2. forge/tools/project.py, `_there`, `no_loop(root, [pattern])` (line 578). Blocks: no, fix before merge.
Input: `project_files: ["s/**"]`, a file `s/a.md`, links back to `s` beside it. Main: `_there` is True at once, even with two loop links, since it stops at the first file. Branch: Loop, so `project.py check` exits 2, and install.py's check after a write reports it as not green. Workspace links in node_modules make such trees. A present file needs no full walk. The dispatch ordered the helper here (its spec, not the builder's slip), so taking this is the Lead's decision; the alternative is to keep the refusal.
Replacement for that line:
```python
    try:
        no_loop(root, [pattern])
    except Loop:  # a file met through no link is there, whatever loops beside it; only an unfound one cannot be judged
        for folder, _, names in os.walk(root):
            at = os.path.relpath(folder, root).replace(os.sep, "/")
            if any(covers([path], name if at == "." else at + "/" + name) and os.path.isfile(os.path.join(folder, name)) for name in names):
                return True
        raise
```
Added at the end of test_check_cannot_judge_a_link_loop:
```python
    (tmp_path / "s" / "no.x").touch()  # found through no link: the loop beside it hides nothing
    assert project.check(str(tmp_path)) != 2 and "a link loop" not in capsys.readouterr().out
```

F3. forge/tools/worklist.py, `print_hints`, the last loop (line 374). Blocks: no, fix before merge.
Input: `set` on a record with a finding, stderr a pipe whose reader has gone. Result: the record is saved, `set L-...` printed, exit 1. With stderr closed (`2>&-`) sys.stderr is None and print writes the hint to stdout, where scripts read the id. Both break the edge "exit code and stdout unchanged".
Replacement for `for line in lines:` and its print:
```python
    if sys.stderr:  # None when closed: print would then take stdout
        try:
            print("\n".join(lines), end="\n" * bool(lines), file=sys.stderr, flush=True)
        except (OSError, ValueError):  # nobody reads it: the exit stays the write's
            sys.stderr = None
```
Added at the end of test_refs_hint:
```python
    monkeypatch.setattr(sys, "stderr", open(os.devnull))  # nobody reads the hint, here a write that fails: the exit stays the write's
    assert box("set", b, "--note", "n")[0] == 0
```
Run on a clone: exit 0 and clean stdout in both cases, the normal hint unchanged; the row is red without the fix.

F4. forge/tests/test_worklist.py, test_take_story. Blocks: no, fix before merge.
A row is owed: `take` is a door, and with its `print_hints(root, got)` replaced by `pass` test_take_story stays green (mutant survived). In the helper `take`, replace the two last lines after `code = ...`:
```python
    out, take.err = capsys.readouterr()
    return code, out.splitlines()
```
and after the `records: %s %s` assert of test_take_story:
```python
    assert take.err.startswith("hint: ") and len(take.err.splitlines()) == 1  # refs is asked of the taken records; this world has no refs.json
```
Run on a clone: green; red when the call is dropped.

N1 (note, no fix asked). `clear` is unsound only at the system's limit of 40 links in one path: a folder first reached through 39 links is marked clear though its links could not be opened, and a shorter road then runs away. Reproduced with a chain of 43 folders outside the tree; files_of ran past an 8 s cap. No real tree of that kind is known.

replacement texts: F1, F2, F3, F4 re-read; not re-read: none. All applied together on a clone: 153 selected rows of test_worklist, test_install, test_project and test_ratchets green. F2 traced on a file beside a loop (True), an absent file with a loop (exit 2), no loop (as before).

## Questions of the Lead
1. The memo is sound but for N1. It is keyed by real folder, and what lies below a folder does not depend on the road to it; a cycle back to a later ancestor would already have been met in the first walk. 3000 random link trees against a walk without the memo: 0 differences (2300 loops, 700 clean). Runaway loops: all refused in that sample. Trees that ended before: a single loop link is now refused. For the lists this is right: main listed one file 41 times and counted it as often. For `_there` it hurts (F2). Unlistable folder: base and branch gave the same answers in all three modes, for all three readers.
2. Confirmed by a run; text and row in F1.
3. BaseException is right: the write is done and the id printed, so Ctrl-C can lose only the hint, and the line names it. The gap is the print after it (F3). The split of check is equal: base and branch gave the same output and exit in 9 worlds, each with and without --base (stale and reasonless allow rows, no allow rows, no legacy rows, unreadable SOURCES.md, not the home, mixed). Time per write here: 0.32 to 0.34 s before, 0.58 to 0.63 s after, five runs each. Fine: under the 2 s limit, and the pane's owner-set allows 30 s.
4. Yes, a row is owed (F4).
5. Yes: only os.rename in move_in is retried, the last try raises into the unchanged refusal, and the sleeps sum to 3.0 s. A true permission fault now waits those 3 s, which is acceptable. That it cures the Windows red stays unproven.

## Edges by name
d1 (L-703DJU): identity on the path, start included: met. Refuse, exit 2, never shortened: met, except install.py (F1). Link and door named: met, the word door missing (F1). Harmless links followed: met. Mutual links: met. No `**`: no walk, met. Only matched folders walked: met; the builder's settlement on the os.walk in product_docs is right. Absent, dangling, unlistable: met. One helper, three users, own refusal class: met; over-applied in `_there` (F2). Times measured: reported, not rerun.
d2 (L-755QAK): PermissionError alone, 5 tries, the four sleeps, text and exit, out never deleted, stage removed, forge_build shares staged, fill once: all met.
d3 (L-756EIN): same judge as check: met. stderr after save and lock: met. add, set, owner-set: met. Allow row silent: met. Reword advice: met. Nothing on no finding: met. Ids resolve: met. Refs raising: met, but exit unchanged fails in F3. Refused write silent: met. Time: met.

## Callers of the guarded readers
- install.py ceiling_notes: traceback (F1).
- size_ratchet, go_checks, refs, product_docs, carry: ratchets.guarded gives exit 2. size_ratchet's figure() prints n/a by its own rule.
- universality, suppress, clone, crap, lint, vulture: caught in their entry or main.
- worklist print_hints: caught. project.check: catches Loop, the only caller of `_there` in forge/tools, hooks and board.
- start_project and models use another files_of.

## Tests, in words
- Loop rows: would have shown the failure; without the check three rows hang to the 20 s cap and one lists the same files over and over.
- Rename row: would have shown it by try count, sleeps, text and leftovers (by reading, and the builder's red-before).
- Hint rows: would have shown it for add, set, repeat and owner-set; not for take (F4) or a dead stderr (F3).
- No duplicate row found; branch volume 88 test lines added against 167 code lines.

## Builder claims
- "(before: a hang)" for install.py is incomplete: with one link main finished (F1). "take's hint untested" holds.
- Not rerun: the equality script over the repository, the timings of size_ratchet, `ci.py --local`.
- CI: no run exists for 6960bfa02 (the host does not know the commit); the Lead owes one on the pull request that carries it.

## Trail
- Read: the whole diff, p1 to p3, d1 to d3, the three records; the callers by grep of `files_of(`, `_there(`, `no_loop`.
- Control: the 12 new rows green in the review tree, status empty before and after.
- probe 1, project.py `_descend`, the clear test made always true below the start: rows failed by timeout and by a wrong list; my filter cut the `outcome:` line, so the kill is read from the FAIL text.
- probe 2, worklist.py take's hint call dropped: outcome: survived (F4).
- probe 3, factory_build.py PermissionError widened to OSError: outcome: invalid (the runner takes path::name, the row is a class method); no kill claimed, no further run (cap of 3).
- Other runs on copies in the scratchpad folder t-11791THK-1.
