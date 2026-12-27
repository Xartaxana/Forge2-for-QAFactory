# Re-review: the fix of the other-vendor command (t-11134VTL attempt 2, L-681YTF)

Critic, task t-11143VTL. Reviewed: `3e5cd21e..542831b9` of `w/t-11134VTL`, against `forge/specs/reviews/20261227-other-vendor-command-code-review.md` (F1, F2, F4 to F10) and the last two sections of `forge/specs/20261227-other-vendor-command-spec.md`.

other-vendor-command fix: fit_with_fixes -- every finding of the verdict is closed and no answer was lost in any single-fault case I ran; four fixes are left, none blocks the merge.
failure_class: capability (N1 to N3 are the patch's own gaps; N4 is spec and page text).

`ov` = `forge/tools/other_vendor.py`, `tov` = `forge/tests/test_other_vendor.py`, lines at 542831b9.

## The verdict's findings

- F1: fixed -- first part created with mode `x`, later part replaced whole, exit 5 keeps the answer. Row `test_an_answer_that_cannot_be_written_is_kept`; mutant `xb` -> `wb` killed. The "replaced whole" half has no row (N2).
- F2: fixed -- new session files are named on stderr and in `session_files`, also when the count cannot be written. Rows: `test_real_sessions`, `test_a_failed_session_is_spent_and_writes_no_part`. The stderr pass-through and the "count it by hand" road have no row (N2).
- F4: fixed -- `ls-tree`, names compared without case, a git failure refused. Row `a Task.md`.
- F5: fixed -- a root with no `.git` is refused; a linked worktree, where `.git` is a file, passes. Row `root a subfolder`.
- F6: fixed -- `--scratch` and `--out` in the home are refused by one loop. Row `out in the home`.
- F7: fixed -- one check for the three words. Rows `model with a bar`, `blank part`.
- F8: fixed -- the argv row passes relative `scratch` and `home`; the builder's mutant was killed.
- F9: fixed -- 900 s and `--no-verify`. No row, none asked: a constant and a flag.
- F10: fixed -- the test on script source is cut; `Path` is still used in the file.

The rows can fail: the new test file on the tool of 3e5cd21e gives `12 failed, 37 passed`. The failures cover F1, F2 and F4 to F7; each stands in a row's body, none at import or collection.

## New findings

**N1, fix before merge, adds no logic. A first part cut short leaves a verdict file that looks whole** (`ov:284-285`). Input: the first session of a slug, the disk fills while the file is written. Result: exit 5 and "its part was not written", but the file stands with a right first line, `sessions: 1` and an answer cut in the middle (reproduced, the tail is `Part two\n\nAN`). Nothing tells the Lead that it is there, and the next `--part` run accepts it and appends to it. Fix: create the empty file exclusively, then fill it by the existing `replace`. A failure then leaves an empty file, which the next run refuses by name. Replacement: Appendix.

**N2, fix before merge, tests only. Three new behaviours have no row that can fail** (`tov:213-229`).
- `replace` made a plain `write_bytes`: `outcome: survived`. The spec's "whole, or not at all" is unguarded.
- The `except` on the count of a failed session disabled: `outcome: survived`.
- The adapter's stderr passed through: by reading, no row looks at it (`capsys` does not see a child's stderr).

Replacement: one new test of two rows, and `capfd` in `test_real_sessions`. Appendix.

**N3, fix before merge, adds no logic. The exit 5 road can lose the price line** (`ov:331-333`). This is the builder's snag; the answer is in the next section.

**N4, fix before merge, text only.**
- Spec, section Exits, still ends at 4. Replace `4 the session failed.` by `4 the session failed; 5 the session ran and its part could not be written (Settled, Exit 5).`
- Spec, the `Exit 5` item, after "the price line has `verdict` null and `error`" add: `, and session_files with the one file the adapter named; it is printed before the answer is kept, so it survives a full disk`.
- Mechanism row: with the patch the code has 301 nonblank lines. Replace `300 nonblank lines of code` by `about 300 nonblank lines of code`.

## The builder's snag

Dropping a guard is right; the reason given is not quite. The two writes are not independent: a full disk stops both when the checkout and the scratch folder share a drive, as they do on this machine. Reproduced with the kept file unwritable: a traceback, nothing on stdout, no file named.

No branch is needed. Print the price line before the kept file is written, and put the adapter's own `harness.session_file` into it. With that the same fault still ends in a traceback, but the price line is out and names the file that holds the answer (rerun, seen). It is two statements swapped and one key.

Text for the skill page, which should go in as the Lead proposes: `After exit 4, exit 5 or a traceback of the command the answer is looked for before a new session is spent: in the file the tool names, else in the newest sessions/*/*/*/rollout-*.jsonl of the exam home. The Lead adds it to the verdict by hand and counts the session; after exit 4 the part's heading line says unproved: exit <n>.`

## New logic

new logic: fit_with_fixes -- N1 to N3; the other inputs hold.

| input | result |
|---|---|
| leftover `.tmp` file | overwritten and gone, part written, exit 0 |
| leftover `.tmp` that is read-only, or a folder | exit 5, verdict untouched, answer kept, the path named |
| verdict held open, read-only or renamed | exit 5, verdict untouched, answer kept |
| slug's file of the same date appears after the check | exit 5, theirs untouched, answer kept |
| slug's file of another date appears after the check | exit 0, two files, both answers whole; the next run is refused, "two verdict files match" |
| the same part name written meanwhile | exit 0, two headings of one name, nothing lost |
| home with no `sessions` folder | exit 4, `session_files` empty |
| a neighbour's older file / newer file | not named / named beside ours, oldest first, as the spec says |
| failed session, first line broken | exit 4, "count it by hand", file untouched |

The two rows with exit 0 need two runs of one slug at a time, which the page forbids ("One session at a time"); no fix asked.

- Refusals before the commit check: fit -- only the order of messages changes; nothing is written before any of them, and `check_verdict` still has the sha.
- The price is now computed before the part is written (`ov:325-327`): a `harness` that is not an object would raise before the write. The adapter always builds an object, a dict and a list there (`codex_arm.py::document`), so this is not a defect.

mechanism row: fit_with_fixes -- the line count (300), about ten git commands (ten counted), exit 5 and K22 are true at 542831b9. "The page's step 2 names it" is not true yet: that is F3, to land with the tool. N4 for the count.

## Standing questions

- TESTS (Q5): fit_with_fixes -- N2. Nonblank lines: 250 test to 300 code; with the patch 271 to 301.
- Spec and silent points (Q1, Q2): fit_with_fixes -- N1, N4; every other line of the last two spec sections is met.
- Seams (Q3): fit -- three files, all the node's own.
- Class (Q4): fit_with_fixes -- N1 is the first-part sibling of the whole-file replace.
- DUPLICATION AND CONSISTENCY (Q6): fit -- `session_files` repeats the glob of `codex_arm.py::session_files` in one line; the spec has the adapter called, never imported. No other second implementation: I read the new functions against `journal.py` and `codex_arm.py`.
- CODE QUALITY (Q7): fit -- the longest function has 29 lines, no dead branch.
- HYGIENE (Q8): fit -- no file under `factory/`.
- RATCHETS (Q9): none raised in the diff. The branch has no pull request, so no CI run exists; the ratchets and the ten seconds of the test file are still owed there.
- ARCHITECTURE, VARIETY (Q10): fit -- no AR-n named or found touched; an unknown git answer is refused, a failed write keeps the work.
- ROLE JUDGMENT IN CODE (Q11): fit -- none.
- ONE ROAD (Q12): fit -- no vendor, project or machine name added.
- Factory node: not applicable.
- otherwise: fit_with_fixes -- cases tried: the table above, a disk that fills (N1, N3), a `.git` that is a file (F5).

siblings, axis 1 (one road for one action): unchanged by the fix diff.

class completeness: surface is the write after a paid session. Walked: first part, later part, count, kept answer, price line, `--out`; faults: held, read-only, renamed, raced, cut short, leftover.

replacement texts: N1 to N4 and the page text re-read, the patch run; not re-read: none. Inputs traced through the patch: first part, later part, same-date race, a leftover `.tmp`, a disk fault on each of the first part, the later part and the count, the kept file unwritable.

## Trail

- Read: the first verdict, the spec, `ov`, `tov` and the fix diff whole; the mechanism row; the skill page; `codex_arm.py` 525-665; `journal.py` 225-262; `mutate_once.py`; K22; `forge/TESTING.md`, Volume.
- All runs in clones under `scratchpad/t-11143VTL-1`; the builder's worktree was only read, its status prints nothing. No Codex session. One `git checkout` in a scratch clone was refused by the `foreign_write` hook, which took it for the main checkout; the clone was made with `git clone -b` instead, and no branch was switched in the main checkout.
- Control at 542831b9: `49 passed in 47.93s`.
- Probes, `forge/tools/mutate_once.py`: `replace` -> `path.write_bytes(data)` on `test_later_parts_keep_the_marks_and_the_first_date`: `outcome: survived`; `"xb"` -> `"wb"` on `test_an_answer_that_cannot_be_written_is_kept`: `outcome: killed`; the count's `except` disabled on `test_a_failed_session_is_spent_and_writes_no_part`: `outcome: survived`. For the two survivors I read the other rows: none reaches that code with a failing write.
- The table: a script with the adapter and the tree build replaced by stand-ins.
- With the patch: `51 passed in 31.59s`. The new test on the tool of 542831b9: `2 failed` (`assert 0 == 5`, `KeyError: 'session_files'`). That it kills the two survivors is read, not run: the three mutant runs are spent.

## Appendix: the patch, against 542831b9

```diff
diff --git a/forge/tests/test_other_vendor.py b/forge/tests/test_other_vendor.py
index 7c2c9e0b..90e9ad18 100644
--- a/forge/tests/test_other_vendor.py
+++ b/forge/tests/test_other_vendor.py
@@ -89,14 +89,14 @@ def head(world, sessions, unread, model="m-1"):
             % (model, world.sha, sessions, unread, SPEC)).encode("utf-8")
 
 
-def test_real_sessions(world, capsys):
+def test_real_sessions(world, capfd):
     """One success and one failure through the adapter as a real process."""
     world.patch.setenv("FAKE_LOG", str(world.base / "fake.log"))
     world.patch.setenv("GIT_DIR", str(world.root / ".git"))  # the adapter's own git must not see it
     world.patch.setattr(ov, "ADAPTER", [sys.executable, "-B", "-c", WRAP.replace("sys.exit", "codex_arm.SETTLE = 0.02; sys.exit")])
     exe = ["--exe", FAKE, "--exe", "ok"]
-    assert world.run(*exe, input=world.input, out=world.out) == 0, capsys.readouterr().err
-    price = json.loads(capsys.readouterr().out)
+    assert world.run(*exe, input=world.input, out=world.out) == 0, capfd.readouterr().err
+    price = json.loads(capfd.readouterr().out)
     [verdict] = world.verdicts()
     assert verdict.read_bytes() == head(world, 1, "none") + b"## Part whole\n\nOK\n"
     assert set(price) == PRICE | HARNESS and price["exit"] == 0 and price["verdict"] == verdict.relative_to(world.root).as_posix()
@@ -107,10 +107,11 @@ def test_real_sessions(world, capsys):
     world.fresh()
     old = set(world.home.rglob("rollout-*"))
     assert world.run("--exe", FAKE, "--exe", "exit1", part="two") == 4
-    said = capsys.readouterr()
-    assert said.err.startswith("other-vendor: session failed: exit 15: ")
+    said = capfd.readouterr()
+    adapter, tool, *files = said.err.splitlines()  # the adapter's own stderr comes through
+    assert adapter.startswith("codex_arm: exit 15: ") and tool.startswith("other-vendor: session failed: exit 15: ")
     [left] = set(world.home.rglob("rollout-*")) - old
-    assert said.err.splitlines()[1:] == ["other-vendor: the session's file, if it ran: %s" % left]
+    assert files == ["other-vendor: the session's file, if it ran: %s" % left]
     failed = json.loads(said.out)
     assert failed["error"] and failed["verdict"] is None and failed["exit"] == 15
     assert failed["session_files"] == [str(left)]
@@ -229,6 +230,29 @@ def test_an_answer_that_cannot_be_written_is_kept(world, capsys, later):
     assert [p.read_bytes() for p in world.verdicts()] == [b"theirs\n"]
 
 
+@pytest.mark.parametrize("later", [False, True])
+def test_a_write_cut_short_leaves_no_half_answer(world, capsys, later):
+    """The new bytes cannot take the verdict's place: it keeps what it had, and a failed session's count is owed by hand."""
+    def full(source, target):
+        raise OSError("disk full")
+
+    world.no_tree()
+    world.stand_in()
+    world.patch.setattr(ov.os, "replace", full)
+    if later:
+        verdict(world)
+    before = [p.read_bytes() for p in world.verdicts()] or [b""]
+    world.reply = (0, json.dumps({"result": "A", "harness": {"session_file": "S"}}).encode())
+    assert world.run(part="two") == 5
+    price = json.loads(capsys.readouterr().out)
+    assert price["verdict"] is None and "disk full" in price["error"] and price["session_files"] == ["S"]
+    world.fresh()
+    world.reply = (7, b"{}")
+    assert world.run(part="two") == (4 if later else 2)  # an empty first file is refused, not added to
+    assert ("count it by hand" in capsys.readouterr().err) is later
+    assert [p.read_bytes() for p in world.reviews.iterdir()] == before
+
+
 def put(path, data=b"x"):
     path.parent.mkdir(parents=True, exist_ok=True)
     path.write_bytes(data)
diff --git a/forge/tools/other_vendor.py b/forge/tools/other_vendor.py
index 43fb90d9..74a86408 100644
--- a/forge/tools/other_vendor.py
+++ b/forge/tools/other_vendor.py
@@ -281,8 +281,8 @@ def write_part(a, path, sha, model, block):
         model, sha, "none" if a.unread is None else a.unread, a.spec)
     data = first.encode("utf-8") + block
     path.parent.mkdir(parents=True, exist_ok=True)
-    with open(path, "xb") as fh:  # x: another run of the slug may have written its part since the check
-        fh.write(data)
+    open(path, "xb").close()  # x: another run of the slug may have written its part since the check
+    replace(path, data)
     return path
 
 
@@ -329,8 +329,9 @@ def session(a, sha, model, path):
         path = write_part(a, path, sha, model, block)
     except (OSError, ValueError) as exc:
         kept = Path(a.scratch, "other-vendor-answer.md")
+        publish(a, {**price, "error": "the part was not written: %s" % exc, "session_files": [harness.get("session_file")]},
+                harness.get("log"))  # first: a full disk stops the next line too, and the answer is in that file
         kept.write_bytes(block)
-        publish(a, {**price, "error": "the part was not written: %s" % exc}, harness.get("log"))
         raise Stop(5, "the session ran, its part was not written: %s" % exc, ["the answer is kept at %s" % kept]) from exc
     publish(a, {**price, "verdict": path.relative_to(a.root).as_posix()}, harness.get("log"))
 
```
