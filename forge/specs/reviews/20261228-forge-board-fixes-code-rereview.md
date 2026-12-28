# Re-review: the board and work-list fix round (t-11404ZSB at 267fb64cc)

Critic t-11425ZSB, 28.12.2026. Reviewed: `git diff 867c02a38 267fb64cc`, 10 files. The decision is the coordinator's.

## Verdict

verdict: blocker -- the nine fixes are in; of the two added faults, the one on hand files is mended for plain names only, and its mend loses the whole list for one kind of row (N1, N2). The patch mends all, tried
failure_class: capability

- edge 1, F1 to F9: fit -- the first patch on 867c02a38 differs from HEAD only in the two added faults, their rows and one count
- edge 2, line_of: fit_with_fixes -- N3; 1,592,305 lines built, none over 200, the door whole in each, no id of the head or the tail cut while there is a tail
- edge 3, hand files: blocker -- N1, N2
- edge 4, a question's answer: fit_with_fixes -- N4; live closes, superseded and twice superseded refuse, words and decisions alike
- edge 5, the rest as before: blocker -- N1; else unchanged
- (Q1) fit to the spec: blocker -- N1, N2
- (Q2) silent points: fit -- an older record is refused, not swapped for the newer one
- (Q3) seams: fit
- (Q4) class completeness: fit_with_fixes -- N2, N3
- (Q5) tests: fit_with_fixes -- N5
- (Q6) DUPLICATION AND CONSISTENCY: fit_with_fixes -- N4
- (Q7) CODE QUALITY: fit -- none found: the changed functions read, complexity 18 at most (limit 20)
- (Q8) line ends: fit -- no CR in the patch
- (Q9) ratchets: fit -- pull request 372 at 267fb64cc, every check green, no raise in the diff
- (Q10) architecture, VARIETY: blocker -- N1: one odd row makes all the others unknown
- (Q11) role judgment into code: fit -- none
- (Q12) one road: fit -- board.js and session_start.py judge one calibration, seven days to the second
- factory rules: n/a -- no `factory/` file in the diff

## Findings

N1, blocks. `session_start.py::dirty_text`: a row with no space is now handed to git even when nothing stands there. For a path outside the project git refuses the whole call. Rows `../nowhere.md` and a changed `forge/BOOT.md`: before `forge/BOOT.md; unknown -- not there: ../nowhere.md`, now `unknown (git exit 128)`. An absent absolute path: the same. Fix: only a name under the root is asked about.

N2, blocks. `session_start.py::gone`, `dirty_text`: the fault this round mends stays for other names.
- `forge/my plans.md` deleted, staged or not: `unknown -- carrier is no path`; the deletion is not told. A folder with a space: the same.
- A Cyrillic name deleted: told as deleted (in octal quotes) and as `not there` in one line.
- `forge/specs/` with the slash, `./forge/BOOT.md`: told both ways too.
Fix: git is asked with `-z` and literal names, and names are compared in one form. Visible change: a staged rename shows as two names, not `a -> b`; names lose their quotes.

N3, fix before merge. `worklist.py::line_of`: half ids remain in two places.
- The top card's text. The forge's list with L-671VOP on top and 12 answers: `top: L-671VOP After L-6...`; the text says L-669CWD, and L-6 is another card. Of the 65 cards, one or two do this at each of four tail sizes; the plain line did before the diff.
- With no answers, a very long release tag (57 characters with all counts at 0) cuts the top card's own id; older than the diff.
Fix: an id at the cut is dropped; the same whole pieces with and without a tail.
The docstring says the release notice stays; it does only while head and short tail fit 200 together (199 at 190 open, `v2.0.0-rc.1`, 12 answers; cut with four-digit counts). The sentence is corrected, the behaviour left.

N4, fix before merge. `worklist.py::done_fields`: a second wording of a refusal the file has (`resolve_refusal`, `words.py::SUPERSEDED_DOOR`), without the door mark. Fix: the existing words.

N5, fix before merge. Tests: two of three mutants survived. Nothing fails when a deleted folder is not recognised, nor when the short tail drops the top card. Fix: rows for both, for quoted names, a name outside the project, and a cut id.

## Seam and class notes

class completeness: axis 1 walked for the calibration (page and hook) and for the refusal of a superseded record (`owner_road` already refuses it). Surface of N1 and N2: a name from a data file handed to git (walked: 37 cases, with globs, colons, slashes, absolute and long names). Surface of N3: a cut at a fixed width.
Left as before the diff: an existing file outside the project, or an empty name, still gives `unknown (git exit 128)`.
replacement texts: N1 to N5 re-read in place and run; not re-read: none. Inputs traced: the 37 hand-file cases, 40,000 random lines, 23 answers. With answers in the line, only lines ending in an id-like piece changed.

## Spot-checks

```text
hand file                      867c02a38              267fb64cc                     patched
deleted, staged or not         not there              forge/BOOT.md                 same
deleted folder                 not there              its files                     same
untracked file                 told                   told                          same
name with a space, deleted     no path                no path                       told
quoted name, deleted           not there              told, and not there           told
absent, outside the project    BOOT.md; not there     unknown (git exit 128)        BOOT.md; not there

lines 1592305 | at 199, 200, 201 and more: 54902 968723 0      (267fb64cc)
lines 1592305 | at 199, 200, 201 and more: 57052 937762 0      (patched)
```

probe (mutate_once.py, clean clone of 267fb64cc, control green):

```text
done_fields: superseded let through      test_question_done_by_decision       outcome: killed
line_of: the short tail with the top id  test_line_leads_to_board_answers     outcome: survived
gone: a folder's files not matched       test_block6_unknowns_and_cut         outcome: survived
```

The survivors were not mutated again after the patch: three runs are the cap.

## Trail

Read: the diff whole; the first verdict; the other vendor's findings 4 and 5; the changed functions and their callers; words.py (resolve_id, id_cause).
Scripts and clones: C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11425ZSB-1 (dirty.py, line.py, idtext.py, dump.py, question.py, cc.py). No board started: board.js is the first patch's, run by its test row.

```text
267fb64cc  test_start_tools.py -k block6                          3 passed
267fb64cc  test_worklist.py -k "line or question_done or view_labels"   18 passed
267fb64cc  test_serve.py -k "board_script or approval_word"       5 passed
267fb64cc  test_hooks.py -k cut_                                  18 passed
267fb64cc with the patch's tests, the two touched rows            2 failed, both at an assertion
patched    test_start_tools.py -k block6                          3 passed
patched    test_worklist.py, the same rows                        18 passed
```

Not run: the test files whole; Linux.

## Patch

Against 267fb64cc, LF; `git apply --check` clean in a clean clone.

````diff
diff --git a/forge/hooks/session_start.py b/forge/hooks/session_start.py
index 63686b0f9..3b7553668 100644
--- a/forge/hooks/session_start.py
+++ b/forge/hooks/session_start.py
@@ -539,10 +539,19 @@ def two_names(names):
     return ", ".join(names[:2]) + (", and %d more" % (len(names) - 2) if len(names) > 2 else "")
 
 
-def gone(root, paths, changed):
-    """The paths that neither stand under root nor are in git's list of changes (a deleted tracked file is in it)."""
-    told = [c for c in paths if any(x == c or x.startswith((c + "/", c + " -> ")) for x in changed)]
-    return [clip(c) for c in paths if c not in told and not os.path.exists(os.path.join(root, c))]
+def under(root, name):
+    """name as git writes it, from root and with `/`, or None when it leads out of root: git refuses the whole list for one such."""
+    full, top = os.path.abspath(os.path.join(root, name)), os.path.abspath(root) + os.sep
+    return full[len(top):].replace(os.sep, "/") if full.startswith(top) else None
+
+
+def gone(root, hand, paths, changed):
+    """(prose, names) of the rows that neither stand under root nor are in git's list of changes (a deleted tracked file is in it)."""
+    away = [c for c in paths if not os.path.exists(os.path.join(root, c))]
+    lost = [c for c in hand if c not in paths]
+    lost += [c for c in away if not any(x == under(root, c) or x.startswith("%s/" % under(root, c)) for x in changed)]
+    prose = [clip(c) for c in lost if " " in str(c) or not isinstance(c, str)]
+    return prose, [clip(c) for c in lost if clip(c) not in prose]
 
 
 def dirty_text(root):
@@ -557,17 +566,18 @@ def dirty_text(root):
     except (KeyError, TypeError):
         return "dirty hand files: unknown -- no writer column in carriers.json (B7)"
     # t-2135 F2: git status on a pathspec that matches nothing exits 0 with no output, so a prose carrier would read `none`
-    # a name without a space is asked about even when nothing stands there: git tells a deletion
-    paths = [c for c in hand if isinstance(c, str) and (" " not in c or os.path.exists(os.path.join(root, c)))]
-    prose = [clip(c) for c in hand if c not in paths]
+    # a name is asked about, prose too, even when nothing stands there: git tells a deletion
+    paths = [c for c in hand if isinstance(c, str) and (under(root, c) or os.path.exists(os.path.join(root, c)))]
     # t-2135 R2: under status.showUntrackedFiles=no an untracked hand file printed nothing and read `none`; the flag pins the view
-    out, why = git_out(root, "status", "--short", "--untracked-files=normal", "--", *paths) if paths else ("", None)
+    # -z: no name comes quoted; without renames each entry is one name
+    out, why = git_out(root, "--literal-pathspecs", "status", "--short", "-z", "--no-renames", "--untracked-files=normal",
+                       "--", *paths) if paths else ("", None)
     if out is None:
         return "dirty hand files: unknown (%s)" % why
-    changed = [x[3:] for x in out.splitlines()]
+    changed = [x[3:] for x in out.split("\0") if x]
     dirty = two_names([clip(x) for x in changed])
     # a new project has no forge/specs yet: a path that neither stands nor is in git's list is told as that, never `none`
-    absent = gone(root, paths, changed)
+    prose, absent = gone(root, hand, paths, changed)
     notes = [why + ", ".join(names) for why, names in (("unknown -- carrier is no path: ", prose), ("unknown -- not there: ", absent)) if names]
     if notes:
         return "dirty hand files: " + "; ".join(([dirty] if dirty else []) + notes)
diff --git a/forge/mechanisms.json b/forge/mechanisms.json
index 8953aee61..90b28698f 100644
--- a/forge/mechanisms.json
+++ b/forge/mechanisms.json
@@ -53,7 +53,7 @@
 {"id": "forge/tools/memory.py", "protects": "an agent starting an idea or a spec finds what was already said, in Russian and in English, and which record replaced which, without reading the transcripts whole.", "origin": "L-97, owner's words W-713VHO (no vectors) and W-715VHO (build it; search in two languages); two measurements of recall, 22.12.2026 (record L-98) and 23.12.2026 (record L-76).", "cost": "one stdlib file run by hand; first refresh about 6 s over 1.2 GB of transcripts, a later find 1 to 3 s; about 6 MB of private text in <memory>/text/, never in git.", "pays": "the Lead and the Architect on the owner's machine; no dispatch depends on it (W-290).", "detector": "calibration check K20 (forge/calibration.md): the window's plans and specs with the `Память:` line, and cases of the owner saying it was already discussed.", "skip": "none: nothing refuses; nobody is made to run it, the start line, the idea-goal skill and the designer's dispatch line name it."},
 {"id": "forge/tools/archive.py", "protects": "every agent transcript stays readable after the host removes it: compressed, verified, never deleted, on the owner's machine only (W-265).", "origin": "L-76; W-265, W-272, W-277; the owner's word of 23.12.2026 (do it now); the script of 01.12 moved under tests.", "cost": "one stdlib file; a detached below-normal process at most once in 20 hours, started by the session start hook; disk in the archive folder, never in git.", "pays": "the Lead and memory.py, which reads the archived transcripts the live stores no longer have.", "detector": "the session start line `archive: ...`; calibration check K21 (archive.py --check --coverage).", "skip": "the hook starts it in the main checkout's session and the session-handoff skill runs it before the close; without the archive folder nothing runs."},
 {"id": "forge/tools/words.py", "protects": "every W- and D- citation in the rule files exists and is live, a principle cited by number resolves to its text inside the forge (commits 3c9d2c4, ef0211c), and no W/D id is issued twice across sessions; the registry merges by union; add refuses mid-merge.", "origin": "plan record S7: P citations were resolved only in the old forge; the owner-words registry is card B3 (commits ef0211c, 3c9d2c4); L-89, W-390; D-43, D-46HOU.", "cost": "about 40 lines and one read of forge/PRINCIPLES.md per check for the P citations, one hash per add; 362 nonblank lines of code now (commit ef0211c); merge3, gate: about 70 lines (estimate).", "pays": "a principle cited by number resolves inside the forge (commit ef0211c); CI time of the `words` job.", "detector": "none -- no calibration row reads words.py; a rule citing a wrong but live id passes the check.", "skip": "the `words` job of forge/ci-jobs.json runs on every pull request and every push to main, release or a v* tag under the required `all-green` (read: forge/ci-jobs.json::words)."},
-{"id": "forge/tools/worklist.py", "protects": "the one work list: one writer, a seal, the owner-value rule, a new queue card names its epic (W-724IMT), so every task, idea and snag has one record instead of a pile (commit 53bc4fa); a neighbour's branch lands by git merge, this tool the stores' merge driver; a stopped merge has one door: abort, remove the cause, merge again; no store write mid-merge; check --base is red on a merge that lost an id; add --discovered-from records where a finding arose, checked by add, check and the merge, with no blocker, priority or release meaning (W-573WAS); every live queue-kind card carries a priority (W-574MQX): add, set, owner-set and repeat refuse to create one without, check is red on one that exists (priority_gap, the one judge); an open card that a closed record or a new owner's word or decision names is looked at in the same change (check --base, named_and_left)", "origin": "plan records 22:20, 22:40 and 22:50 of 25.11.2026 (commit 53bc4fa); D-43, D-46HOU, D-48HOU, L-89; PR 102, W-573WAS; W-574MQX, W-575MQX, W-576MQX, W-577MQX, W-579MQX (19.12.2026: 169 given in commit 2e80440; 190 live queue cards carry P1 44, P2 80, P3 66), spec forge/specs/20261219-priority-required.md; the owner's word of 27.12.2026 (W-880CWD): 54 of 96 open cards changed by one sweep", "cost": "771 lines of code and 45 tests in 8 s at the first build; 1850 nonblank lines now; merge3, driver, gate, loss detector: about 220 lines with tests (estimate); the priority rule: about 35 lines and one test table (estimate); per use, one --priority argument on add and a priority before a reopen; one `set` call a flagged card, 58 flags in 15 days measured", "pays": "when every task, idea and snag has one record instead of a pile (commit 53bc4fa); the merge rows under ci:tests; the agent that adds or reopens a card judges its importance (P1-P3) at that moment", "detector": "none -- no calibration row reads the seal, schema or merge; the `worklist` job checks its seal and schema, not that records get acted on; the merge rows under ci:tests; the priority rule: calibration row PR1 (forge/calibration.md), the owner's moves of agents' priorities; the named-and-left rule: calibration row K26 (forge/calibration.md), the ten open cards with the oldest last change", "skip": "the `worklist` job of forge/ci-jobs.json runs `worklist.py check` on every pull request and every push to main, release or a v* tag under the required `all-green` (read: forge/ci-jobs.json::worklist); the merge rows run under ci:tests; the priority rule sits in add_checks, set_checks, owner_checks, cmd_repeat and cmd_check: every write road and the worklist job"},
+{"id": "forge/tools/worklist.py", "protects": "the one work list: one writer, a seal, the owner-value rule, a new queue card names its epic (W-724IMT), so every task, idea and snag has one record instead of a pile (commit 53bc4fa); a neighbour's branch lands by git merge, this tool the stores' merge driver; a stopped merge has one door: abort, remove the cause, merge again; no store write mid-merge; check --base is red on a merge that lost an id; add --discovered-from records where a finding arose, checked by add, check and the merge, with no blocker, priority or release meaning (W-573WAS); every live queue-kind card carries a priority (W-574MQX): add, set, owner-set and repeat refuse to create one without, check is red on one that exists (priority_gap, the one judge); an open card that a closed record or a new owner's word or decision names is looked at in the same change (check --base, named_and_left)", "origin": "plan records 22:20, 22:40 and 22:50 of 25.11.2026 (commit 53bc4fa); D-43, D-46HOU, D-48HOU, L-89; PR 102, W-573WAS; W-574MQX, W-575MQX, W-576MQX, W-577MQX, W-579MQX (19.12.2026: 169 given in commit 2e80440; 190 live queue cards carry P1 44, P2 80, P3 66), spec forge/specs/20261219-priority-required.md; the owner's word of 27.12.2026 (W-880CWD): 54 of 96 open cards changed by one sweep", "cost": "771 lines of code and 45 tests in 8 s at the first build; 1848 nonblank lines now; merge3, driver, gate, loss detector: about 220 lines with tests (estimate); the priority rule: about 35 lines and one test table (estimate); per use, one --priority argument on add and a priority before a reopen; one `set` call a flagged card, 58 flags in 15 days measured", "pays": "when every task, idea and snag has one record instead of a pile (commit 53bc4fa); the merge rows under ci:tests; the agent that adds or reopens a card judges its importance (P1-P3) at that moment", "detector": "none -- no calibration row reads the seal, schema or merge; the `worklist` job checks its seal and schema, not that records get acted on; the merge rows under ci:tests; the priority rule: calibration row PR1 (forge/calibration.md), the owner's moves of agents' priorities; the named-and-left rule: calibration row K26 (forge/calibration.md), the ten open cards with the oldest last change", "skip": "the `worklist` job of forge/ci-jobs.json runs `worklist.py check` on every pull request and every push to main, release or a v* tag under the required `all-green` (read: forge/ci-jobs.json::worklist); the merge rows run under ci:tests; the priority rule sits in add_checks, set_checks, owner_checks, cmd_repeat and cmd_check: every write road and the worklist job"},
 {"id": "forge/worklist-rows.yaml", "protects": "the kinds and topics a work-list record may carry are one table, so a record with an unknown kind is refused (card B11).", "origin": "B11: the one work list, with its rows file in the first commit (commit 53bc4fa).", "cost": "25 nonblank lines of data; read by worklist.py and carry.py on every check (read: forge/tools/worklist.py).", "pays": "CI time of the `worklist` job, and the role that adds a kind (read: forge/ci-jobs.json::worklist).", "detector": "none -- no calibration row reads the work-list rows; the job checks kind and topic ids, not their use.", "skip": "worklist.py check reads it in the `worklist` job on every pull request and every push to main, release or a v* tag under the required `all-green` (read: forge/ci-jobs.json::worklist)."},
 {"id": "forge/worklist.yaml", "protects": "the one work list of tasks, ideas, bugs and open owner questions, written only through worklist.py, so nothing the owner or a worker raised lives only in chat (card B11).", "origin": "plan records 22:20, 22:40 and 22:50 of 25.11.2026; rows added per snag, the latest in the N3 defect record L-100 (commits 53bc4fa, 45e0095).", "cost": "102 nonblank lines of data, growing per record; read by worklist.py, refs.py, words.py and session_start.py (read: forge/tools/worklist.py).", "pays": "the Lead reads it at every session start; CI time of the `worklist` job (read: forge/hooks/session_start.py).", "detector": "none -- no calibration row reads the seal, schema or merge; the `worklist` job checks its seal and schema, not that records get acted on; the priority rule: calibration row PR1 (forge/calibration.md), the owner's moves of agents' priorities", "skip": "worklist.py check verifies the seal in the `worklist` job on every pull request and every push to main, release or a v* tag under the required `all-green` (read: forge/ci-jobs.json::worklist)."},
 {"id": "settings:budget.py", "protects": "the hook file budget.py runs at the PreToolUse event only through this entry of .claude/settings.json, so a hook that is written but not wired protects nothing (commit 940d569).", "origin": "card B5 only, no run or case named: commit 940d569 places the hook (commit 940d569).", "cost": "one Python process per matching PreToolUse event (read: .claude/settings.json::hooks.PreToolUse).", "pays": "every session, the Lead and workers, at each matching event (read: .claude/settings.json::hooks.PreToolUse).", "detector": "the session start line `hooks: harness <w> of <n> wired` prints a hook that is not wired (read: forge/hooks/session_start.py::harness_text) (read: forge/hooks/session_start.py::harness_hooks).", "skip": "the host reads .claude/settings.json at the PreToolUse event; a removed entry is seen by the `hooks:` start line, on discipline alone -- that line (read: .claude/settings.json::hooks.PreToolUse)."},
diff --git a/forge/tests/test_start_tools.py b/forge/tests/test_start_tools.py
index 83196f5c5..57c9f4421 100644
--- a/forge/tests/test_start_tools.py
+++ b/forge/tests/test_start_tools.py
@@ -3,6 +3,7 @@
 import datetime
 import json
 import os
+import shutil
 import pytest
 import subprocess
 import sys
@@ -94,6 +95,13 @@ def test_block6_unknowns_and_cut(tmp_path, monkeypatch):  # card edges: no write
     monkeypatch.setattr(snapshot, "carrier_rows", lambda r: ([{"carrier": c, "writer": "hand"} for c in ("forge/BOOT.md", "forge/specs")], ""))
     os.remove(os.path.join(root, "forge", "BOOT.md"))
     assert "dirty hand files: forge/BOOT.md; unknown -- not there: forge/specs" in out()  # a tracked file that was deleted is git's to tell
+    os.mkdir(os.path.join(root, "my plans"))
+    names = ["forge/caf%s.md" % chr(233), "my plans/a.md"]  # git quotes both; for a name out of the project it refuses the whole list
+    [open(os.path.join(root, n), "w").write("x") for n in names]
+    subprocess.run(["git", "-C", root, "add", "--", *names], check=True)
+    os.remove(os.path.join(root, names[0])), shutil.rmtree(os.path.join(root, "my plans"))
+    monkeypatch.setattr(snapshot, "carrier_rows", lambda r: ([{"carrier": c, "writer": "hand"} for c in (names[0], "my plans/", "../away.md", "some prose")], ""))
+    assert "dirty hand files: %s, %s; unknown -- carrier is no path: some prose; unknown -- not there: ../away.md" % tuple(names) in out()
     p = {"nb": ("neighbours: 0 dirty", "[cut: neighbours, dirty hand files]"), "sid": "s", "hooks": "h", "boot": "b", "git": "g", "field": "f",
          "check": "", "work": "", "now": "n", "last": "l", "snap": "s", "open": "o", "old": ("o", "o"), "wt": ("w", "w")}
     assert "refused here" in sst.render(p, 4) and "[cut: neighbours, dirty hand files]" in sst.render(p, 4)
diff --git a/forge/tests/test_worklist.py b/forge/tests/test_worklist.py
index 023d9f2d2..1fa9a4f97 100644
--- a/forge/tests/test_worklist.py
+++ b/forge/tests/test_worklist.py
@@ -4,6 +4,7 @@
 import io
 import json
 import os
+import re
 import shutil
 import string
 import subprocess
@@ -1882,6 +1883,10 @@ def test_line_leads_to_board_answers(box):
     view.update(release_error=None, newest_tag="v2.0.0", counts=dict(view["counts"], release_passed=12))
     short = wl.line_of(view, tails)  # the owner's release notice stays whole, no id is cut in half
     assert "12 marked not done -- ask the owner; " in short and short.endswith(tails[1]) and len(short) <= 200
+    view["top"] = [dict(view["top"][0], text="after L-669CWD " * 9)]
+    seen = [wl.line_of(dict(view, release_error="e" * room), t) for room in range(61) for t in (tails, ("",))]
+    assert not [x for x in seen if len(x) > 200 or re.search(r"L-\d*[A-Z]*\.\.\.", x)]  # no id is cut: L-6 names another card
+    assert any("; top: " in x and x.endswith(tails[1]) for x in seen)  # the answered ids give way before the top card
     shown = box("view", "--for", "owner")[1]
     assert "said 7" in shown and "said 8" in shown and "said 9" not in shown
     with open(registry, "w") as fh:  # her later word replaces the answer: nothing is left to read
diff --git a/forge/tools/worklist.py b/forge/tools/worklist.py
index 57a6bfdca..a7b55c6ec 100644
--- a/forge/tools/worklist.py
+++ b/forge/tools/worklist.py
@@ -1063,7 +1063,7 @@ def done_fields(rec, a, session, ts, root):
             raise Refuse("done on a question needs --answer W-<n> or D-<n> that resolves; an answer that stands in a spec or was "
                          "decided in the work: record a decision by words.py add, then --answer D-<n>")
         if got[1]:  # the question would keep an answer that no longer holds
-            raise Refuse("%s is superseded by %s: name the record that holds now" % (a.answer, got[1]))
+            raise Refuse("cannot resolve %s: superseded by %s %s" % (a.answer, got[1], words.SUPERSEDED_DOOR))
         rec["answer"] = a.answer
         return
     if not a.commit or not SHA_RE.fullmatch(a.commit):
@@ -1381,9 +1381,12 @@ def answers_tail(root, rows, data):
     return said + " (%s%s)" % (", ".join(ids[:3]), ", ..." if len(ids) > 3 else "") + door, said + door
 
 
+HALF_ID_RE = re.compile(r"\W*\b[A-Za-z]{1,2}-\d*[A-Z]*$")  # what a cut can leave of an id: L-6 of L-669CWD names another card
+
+
 def line_of(view, tails=("",)):
-    """At most 200 characters. With a tail the pieces give way whole, never half an id: the top card's text, its key but the id, the
-    ids of the tail, the top card; the counts and the release notice stay."""
+    """At most 200 characters. The pieces give way whole, never half an id: the top card's text, its key but the id, the ids of the
+    tail, the top card; then the end of the counts and the release notice."""
     c, pr = view["counts"], view["counts"]["per_priority"]
     head = "work list: %d open (P1 %d, P2 %d, P3 %d), %d to re-decide, architect: %d, owner: %d" % (
         c["total"], pr["P1"], pr["P2"], pr["P3"], c["redecide"], c["for_architect"], c["for_owner"])
@@ -1393,18 +1396,15 @@ def line_of(view, tails=("",)):
         head += ", release %s: %d marked not done -- ask the owner" % (view["newest_tag"], c["release_passed"])
     t = view["top"][0] if view["top"] else None
     lead = "; top: %s %s #%s %s " % (t["id"], t["milestone"] or "no milestone", t["rank"], t["priority"] or "-") if t else ""
-    tail = tails[-1]
-    if tail:
-        brief = "; top: %s " % t["id"] if t else ""
-        forms = ((tails[0], lead), (tails[0], brief), (tail, brief))
-        tail, lead = next((f for f in forms if len(head + f[1].rstrip() + f[0]) <= 200), (tail, ""))
+    brief = "; top: %s " % t["id"] if t else ""
+    forms = ((tails[0], lead), (tails[0], brief), (tails[-1], brief))
+    tail, lead = next((f for f in forms if len(head + f[1].rstrip() + f[0]) <= 200), (tails[-1], ""))
     limit = 200 - len(tail)
     if not lead:
         return clipped(head, limit) + tail
     room = min(60, limit - len(head) - len(lead))  # the key can take 60 characters (I6): the text gives way, the line keeps 200
-    text = t["text"] if len(t["text"]) <= room else t["text"][:max(0, room - 3)] + "..."
-    out = (head + lead + text) if room > 3 else (head + lead).rstrip()
-    return clipped(out, limit) + tail  # a long release error in the head can leave the key no room: the cap holds (I6)
+    text = t["text"] if len(t["text"]) <= room else HALF_ID_RE.sub("", t["text"][:max(0, room - 3)]) + "..."
+    return ((head + lead + text) if room > 3 else (head + lead).rstrip()) + tail
 
 
 def clipped(text, limit):
````
