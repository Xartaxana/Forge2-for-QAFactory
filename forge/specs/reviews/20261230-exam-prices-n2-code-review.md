# Code review: N2 of the exam-prices spec (t-11761QAK, critic)

Branch w/t-11758QAK, head 381d4d4ef (77ed21590 code, 3a82c96bd rules, 381d4d4ef ratios). Spec: forge/specs/20261230-exam-prices-private-spec.md, sections 1 and 4, node N2, section 6. All sums below are made up; a real one would read [n].

## Verdict lines

- branch w/t-11758QAK: blocker -- F1: the spending cap passes with exit 0 while not one run of this exam has a price
- failure_class: capability (the spec says "its total covers this exam's runs"; the script counts every exam of the base)
- 77ed21590, seeded.py: fit_with_fixes -- no priced byte reached the tree at any of 81 writes; F4 is in the line it prints
- 77ed21590, status.py: blocker -- F1
- 77ed21590, summarise.py: fit -- same map, own runs only
- 77ed21590, tests: fit_with_fixes -- three mutants killed; the cap has no row (F1 gives one)
- 3a82c96bd, EXAMS.md rules: fit_with_fixes -- F2, F3, F5, F6, F7, F9
- 381d4d4ef, ratios: fit_with_fixes -- every ratio agrees with the amount it replaced; F8 (where the unit is found) and the landing order
- class completeness: writers of a row walked: `append` (run rows, score rows), `record` (run, reuse, resume, judge), `keep_judge` (lot.json, judges/), `close` (finished, cut, resumed), the residual files, both report scripts, the driver logs; readers: section 6 of the spec. Nothing left outside the fixes.
- Q1 fit to the spec: blocker -- F1; the rest of "does" 1 to 6 is there
- Q2 silent points: fit_with_fixes -- F4; an unknown fault is named by its type, which is the safe way
- Q3 seams: fit -- additive, nothing reordered
- Q4 class: fit -- the older copies of status.py and summarise.py in main-20261225 are records by section 6
- Q5 tests: fit_with_fixes -- see F1, the new row; no duplicate row; each `expected from` names its source
- Q6 DUPLICATION AND CONSISTENCY: none found: grep of `drop_money`, `runs.jsonl`, `"price"` over `*.py`; the one row function is `run_share.row`
- Q7 CODE QUALITY: none found: read `append`, `record`, `send_prices`, `close` and both scripts; no new function over 60 lines or 3 levels
- Q8 line ends: fit -- the files hold no CR before or after
- Q9 ratchets: not answered -- the branch is on no remote and has no CI run; attach it before the merge
- Q10 architecture and VARIETY: fit -- no AR-n invariant touched; a send that fails blocks nothing
- Q11 judgment in code: fit -- code reads data only
- Q12 one road: fit -- one writer for every set, role and model; the cloud branch is the existing `on_cloud`
- factory node: n/a -- measuring tools of this repository, no package file
- otherwise: tried an unknown fault (type name, exit kept), an unknown price beside known ones (counted), no price at all (F1: fails), a cloud host with no token (F2)
- docs: `docs: none` stands -- no page under forge/docs tells of the exam tool or of `run_share.py`; "no price is sent" in forge/docs/spend-devices.md speaks of the counts of `spend_share.py` and stays true of them
- replacement texts: F1 to F9 re-read; not re-read: none

## Findings

**F1. The cap counts other exams, so an unknown price passes it.** measure/runs/forge-roles/all-20261202/status.py:17-37. Blocks.
`launched` and `figures` run over the whole base. Input: an earlier exam of the set with 3 priced runs in the default copies folder; this exam's 4 runs under another `FORGE_COPIES`; cap 8. Output: `new USD 0.00` for this exam, `measured runs with no figure: 4`, exit 0. Expected by the spec: `cap not judged`, exit 9. The drivers would spend on with no stop. From the second exam after this lands, one old figure is enough to switch this guard off.
The same scope makes the guide say two things: "The cap is this exam's budget" and "add to the cap the total it showed before the launch". The count of runs with no figure would also hold every run made before this change, so this exam's own unpriced runs do not show in it.
The smaller and safer form: count this exam's runs alone, by the stamp a run id begins with. The cap is then the budget, with nothing to add. Patch 1 and texts E1, E2. The new test row is red on the reviewed script (3 failed) and green with the patch.

**F2. On a cloud host the step's own send cannot be expected to work, and the guide does not say so.** measure/seeded/EXAMS.md, section 10.5 item 4. Fix before merge.
Item 5 starts each step with `<clean>`, which removes `GH_TOKEN` and `GITHUB_TOKEN`. On a cloud host `spend_share.host_says` asks `gh`, with the step's environment, whether the repository is private. Here `gh` with no token and no login exits 4 before any call, which reads as `unknown`, so nothing is sent. Whether a cloud host gives `gh` another login: estimate, not verified. An operator who repeats the printed command with the `<clean>` prefix, as every other command of 10.5 has it, fails again, and the rows die with the container. Text E7.

**F3. `run_share.py check` does not read a new file.** EXAMS.md, section 10.5 item 4. Fix before merge.
`check` lists what git knows. Input: an untracked report folder with a made-up `usd` in summary.json and `TOTAL USD` in a log. `check` names neither file; after `git add` it names both. An operator who runs it before adding commits the sums. `strip <folder> --dry` names both at once. Text E7.

**F4. The command in the `prices not sent` line does not survive a shell, and the line promises a retry nobody makes.** measure/tools/seeded.py:1592-1604. Fix before merge.
(a) The path has unquoted backslashes. In Git Bash the printed command answered `C:Users...runs.jsonl: absent or empty`, exit 1; a folder with a space breaks it in any shell. (b) With no network the line holds `the next run tries again`. The next step sends its own file only. Patch 2.

**F5. Nobody reads the line.** EXAMS.md, Part B step 12. Fix before merge.
Steps run detached, one log each. Step 12 has the operator search the logs for `cleanup failed:` only, so a failed send stays unseen. Text E5.

**F6. The strip has no answer for exits 1 and 3, and stands twice.** EXAMS.md, Part B steps 10 and 11. Fix before merge.
With no setting `strip` exits 3 and leaves every sum in place; the guide goes on to the commit. Step 10 also places it before step 11 writes summary.json. Texts E4a, E4b.

**F7. After a killed step the operator cannot find the file.** EXAMS.md, section 6, Price fields. Fix before merge.
The full file stands under `<stamp>`, the result folder has a day name, and a killed step has no `finished.txt`, the only place the guide names for the stamp. A step that ends in an exception sends nothing and prints nothing either; the text speaks of a killed run only. Text E6.

**F8. The pointer to the unit does not lead to it.** EXAMS.md, Part B step 2. Fix before merge.
summary.json holds one `usd` per folder, arm and judge runs together, not the price of an arm run. The private copy has that file only after N3. On a host that cannot fetch, the budget cannot be turned into the cap's USD at all. Text E3.
Landing order (I1): this file's amounts are cut by hand, so `strip` will not send them. Before the branch lands, in bash: `git show 3a82c96bd:measure/seeded/EXAMS.md > <scratch>/EXAMS.md`, then `python -B measure/tools/run_share.py send <scratch>/EXAMS.md --as measure/seeded/EXAMS.md`, until `sent: 1 file`. I did not check whether it was done, since the setting file is closed to me.

**F9. `finished` is shown before the step has sent.** EXAMS.md, Part B step 8. Fix before merge.
`close` writes finished.txt, then sends. The send may wait 600 s for the lock and then run to a deadline of 600 s; after it each network call is capped at 1 s. So a step can live about 20 minutes longer with nothing new in its log, and an operator who trusts `finished` may stop it there. The driver only waits; the exit is as before. Read from the code; with the wait set to 4 s a held lock gave 5.1 s, one line, exit 0. Text E8.

## Seam and class notes

- **Priced bytes.** I scanned the whole result tree after each of 81 writes of a step whose price, token count, harness cost and `finding` were marked numbers: no hit in rows, scores, lot.json, judges/, finished.txt, nor in stdout. Control: the full file holds the mark. The driver logs hold no sum; summary.json does until `strip` (F6).
- **Kill between the two appends.** The full file has one row more than the tracked one, never fewer. A torn last line is skipped by `prices`; the other rows are read.
- **Second step the same day.** It is sent as `<day>-2`. Two trees that give one name stand side by side in the private copy, the second with 12 hex of its hash.
- **Resumed step.** It writes a full file of its own; reused rows come in cut form, and their prices stand in the first step's file.
- **A new number under an unknown name.** `append` drops the `unknown key` hits of `run_share.row`, so such a field would enter the tree. No run row has one today, and N4's `check`, which also runs before a push, names it. No fix asked.
- **Ratios.** Recomputed from the replaced amounts: all within rounding. In the new file neither my pattern nor `strip --dry` finds a sum or a token count; on the old file the same pattern hits line 97 four times. No ratio is a share of an amount given in the file.
- **The whole of the ratios is still public elsewhere**: forge/specs/20261202-exam-guide-draft-2.md (two places), forge/specs/20261203-seeded-keys-k1-draft.md, forge/archive/reviews/t-9228-exam-guide-plan.md, and under measure/runs until N3. These three files belong on N5's list by name: one of them left gives every amount back. In the registries and journals that stay I found estimates and stops of the exam, not the unit.

## Replacement texts

Patch 1 and Patch 2 with their tests, as applied and run in a scratch clone of the head (7 passed: the cap row, the priced step, reuse and resume; the cap rows red on the old status.py). Inputs traced for patch 1: no figure, some, over the cap, earlier exam priced, another `FORGE_COPIES`. For patch 2: no setting, an unknown fault, a good send.

```diff
diff --git a/measure/runs/forge-roles/all-20261202/status.py b/measure/runs/forge-roles/all-20261202/status.py
index d171a380b..71dd48cde 100644
--- a/measure/runs/forge-roles/all-20261202/status.py
+++ b/measure/runs/forge-roles/all-20261202/status.py
@@ -2,6 +2,7 @@
 """Read-only status of the running exam: per result folder the model, arm runs, spend, harness, unmeasured; the total spend."""
 import json, os, sys, collections
 BASE = "C:/QAFactory/forge2-wt/single-exam/measure/runs/forge-roles/all"
+SINCE = "20261202"  # the UTC day of this exam's first launch, or more of the stamp its run ids begin with: earlier runs are not counted
 ROOT = os.path.abspath(os.path.join(BASE, "..", "..", "..", ".."))  # BASE is <root>/measure/runs/forge-roles/<set>
 sys.path.insert(0, os.path.join(ROOT, "measure", "tools"))
 import run_share, seeded  # a tracked row holds no price: it stands in the full rows under this computer's copies root
@@ -18,7 +19,7 @@ total, seen, launched, figures, none = 0.0, set(), 0, 0, 0
 for d in sorted(os.listdir(BASE)):
     f = os.path.join(BASE, d)
     r = rd(f, "runs.jsonl"); s = rd(f, "scores.jsonl")
-    fresh = [x for x in r if x.get("run") not in seen]
+    fresh = [x for x in r if x.get("run") not in seen and str(x.get("run")) >= SINCE]
     seen.update(x.get("run") for x in r)
     usd = sum(PRICES.get(x.get("run"), 0.0) for x in fresh); total += usd
     launched += len(fresh); figures += sum(x.get("run") in PRICES for x in fresh)
@@ -32,7 +33,7 @@ for d in sorted(os.listdir(BASE)):
           "bad catch %d" % sum(1 for x in s if x.get("catch") not in ("caught", "missed")),
           "finished" if os.path.isfile(os.path.join(f, "finished.txt")) else "running")
 print("TOTAL USD %.2f" % total)
-print("measured runs with no figure: %d" % none)
+print("runs of this exam (since %s): %d, measured with no figure: %d" % (SINCE, launched, none))
 if len(sys.argv) > 1:
-    if launched and not figures: print("cap not judged"); sys.exit(9)  # an unknown price never passes a cap
+    if not figures: print("cap not judged"); sys.exit(9)  # an unknown price never passes a cap
     sys.exit(0 if total < float(sys.argv[1]) else 9)
diff --git a/measure/tests/test_seeded.py b/measure/tests/test_seeded.py
index a5a287f44..33c35da52 100644
--- a/measure/tests/test_seeded.py
+++ b/measure/tests/test_seeded.py
@@ -8,6 +8,7 @@ import glob
 import io
 import json
 import os
+import re
 import shutil
 import subprocess
 import sys
@@ -2004,7 +2005,8 @@ def test_a_priced_step_ends_the_same_with_or_without_the_send(world, monkeypatch
     assert [r["price"] for r in seeded.read_jsonl(file)] == [0.5] * len(rows)
     said = [ln for ln in capsys.readouterr().out.splitlines() if ln.startswith("prices not sent")]
     rel = "measure/runs/forge-roles/critic/%s/runs.jsonl" % os.path.basename(folder)
-    tail = "): they stand only in %s; run python -B measure/tools/run_share.py send %s --as %s" % (file, file, rel)
+    file = file.replace("\\", "/")
+    tail = '): they stand only in %s; run python -B measure/tools/run_share.py send "%s" --as %s' % (file, file, rel)
     tail += " before this session ends, or they are gone" if cloud else ""
     assert [ln.startswith("prices not sent (" + why) and ln.endswith(tail) and "held" not in ln for ln in said] == [True] * bool(why), said
 
@@ -2022,3 +2024,20 @@ def test_rows_in_the_cut_form_are_reused_and_resumed(world, monkeypatch):  # exp
         before, after = runs_of(first, who), runs_of(folders(root)[-1], who)
         assert {r["figures"] for r in before} == {"private"}
         assert len(before) == 2 and [r["run"] for r in after] == [r["run"] for r in before], (who, before, after)
+
+
+@pytest.mark.parametrize("mine, code, said", [  # expected from: spec 20261230-exam-prices-private, N2 does 5
+    ([None, None], 9, "cap not judged"), ([2.0, None], 0, "measured with no figure: 1"), ([5.0, 5.0], 9, "TOTAL USD 10.00")])
+def test_the_cap_judges_the_runs_of_this_exam_alone(tmp_path, mine, code, said):
+    base = tmp_path / "forge-roles" / "s"
+    for stamp, sums in (("20260101T0", [7.0]), ("20260202T0", mine)):
+        rows = [{"run": "%s-T-bare-%d" % (stamp, i), "arm": "bare", "status": "measured", "price": p} for i, p in enumerate(sums)]
+        seeded.append(str(tmp_path / "copies" / "forge-roles" / "s" / stamp / "runs.jsonl"), rows, full=True)
+        seeded.append(str(base / stamp[:8] / "runs.jsonl"), rows)
+    text = seeded.text_at(os.path.join(seeded.ROOT, "measure", "runs", "forge-roles", "all-20261202", "status.py"))
+    for name, value in (("BASE", str(base)), ("SINCE", "20260202"), ("ROOT", seeded.ROOT)):
+        text = re.sub(r"(?m)^%s = .*" % name, lambda _: "%s = %r" % (name, value), text)
+    (tmp_path / "status.py").write_text(text, encoding="utf-8")
+    got = subprocess.run([sys.executable, "-B", str(tmp_path / "status.py"), "9"], capture_output=True, text=True,
+                         env=dict(os.environ, FORGE_COPIES=str(tmp_path / "copies")))
+    assert (got.returncode, said in got.stdout) == (code, True), got
diff --git a/measure/tools/seeded.py b/measure/tools/seeded.py
index db27d4241..7290f9dd0 100644
--- a/measure/tools/seeded.py
+++ b/measure/tools/seeded.py
@@ -1598,9 +1598,11 @@ def send_prices(ex):
         why = "the file is absent or empty" if run_share.send(ex.root, file, rel) else None
     except Exception as exc:
         why = " ".join(str(exc).split()) if isinstance(exc, run_share.memory.Refuse) else type(exc).__name__
+        why = why.removesuffix("; " + spend_share.AGAIN)  # no later step sends this file
     if why:
         gone = " before this session ends, or they are gone" if spend_share.on_cloud() else ""
-        print("prices not sent (%s): they stand only in %s; run python -B measure/tools/run_share.py send %s --as %s%s"
+        file = file.replace("\\", "/")  # quoted and with `/`, the command runs in PowerShell and in bash
+        print('prices not sent (%s): they stand only in %s; run python -B measure/tools/run_share.py send "%s" --as %s%s'
               % (why, file, file, rel, gone))
```

EXAMS.md; each old text stands exactly once, and `strip --dry` on the result prints `nothing to cut`.

**E1.** Replace
> status.py `BASE` (`<worktree>/measure/runs/forge-roles/<set>`).

with
> status.py `BASE` (`<worktree>/measure/runs/forge-roles/<set>`) and `SINCE` (the UTC day of this exam's first launch, `<yyyymmdd>`; after an earlier exam of the same UTC day, as much of the first run id's stamp as tells the two apart).

**E2.** Replace
> `measured runs with no figure: <n>`; exit 9 at the cap. The cap is this exam's budget, given on the command line and written into no tracked file. A tracked row holds no price: status.py reads it from the full rows the steps left under this computer's copies_root (run it with the drivers' `FORGE_COPIES`), so the total is this computer's, earlier exams of the base it still holds included: add to the cap the total it showed before the launch. With a cap and launched runs of which not one has a figure it prints `cap not judged` and exits 9; with some figures it judges their sum.

with
> `runs of this exam (since <SINCE>): <n>, measured with no figure: <m>`; exit 9 at the cap. The cap is this exam's budget in USD (step 2), given on the command line and written into no tracked file; the total holds the runs of this exam alone, those whose id begins at `SINCE` (step 1) or later. A tracked row holds no price: status.py reads it from the full rows the steps left under this computer's copies_root, so run it on the drivers' computer with the drivers' `FORGE_COPIES`. With a cap and not one figure it prints `cap not judged` and exits 9: before the first run has ended, read again later; after that the spending is unknown (a wrong `FORGE_COPIES` or `SINCE`, or no run was priced), so find out why before anything more is launched. With some figures it judges their sum.

**E3.** Replace
> (the sums stand in the private copy: `run_share.py fetch`, summary.json of all-20261202)

with
> (the amounts stand in the private copy of this step: `python -B <task worktree>/measure/tools/run_share.py fetch` prints a folder, and `measure/seeded/EXAMS.md` in it holds them; where it cannot be fetched, the unit in USD is the mean `price` of the arm runs of one priced model in a full `runs.jsonl` of this computer, section 6, Price fields, divided by that model's multiple)

**E4a.** Replace
>  Before its commit: `python -B <task worktree>/measure/tools/run_share.py strip <report folder>` (it sends every file it cuts whole to the private repository, then cuts the amounts).

with
>  Its amounts are cut before its commit (step 11).

**E4b.** Replace
> Run `python -B <task worktree>/measure/tools/run_share.py strip <report folder>` before the commit.

with
> Then, as the last act before the commit, `python -B <task worktree>/measure/tools/run_share.py strip <report folder>`: it sends every file it is to cut whole to the private repository, then cuts the amounts. Commit on exit 0 only. Exit 1: a named file still holds an amount; send it whole (`python -B <task worktree>/measure/tools/run_share.py send <file> --as <its path from the root>`), take the amount out by hand and run `strip` again. Exit 3: nothing was cut and the line says why; mend that and run it again, or leave out of the commit every file that `strip <report folder> --dry` names.

**E5.** Replace
> read every step log for `cleanup failed:`;

with
> read every step log for `cleanup failed:` and for `prices not sent`, and run the command each line of the second kind prints;

**E6.** Replace
> a run killed before its end leaves the full file on the disk, sent by `python -B <task worktree>/measure/tools/run_share.py send <file> --as measure/runs/forge-roles/<set>/<folder>/runs.jsonl`.

with
> a step that was killed or ended in an error sends nothing and prints no such line: its full file stands on the disk and is sent by `python -B <task worktree>/measure/tools/run_share.py send <file> --as measure/runs/forge-roles/<set>/<folder>/runs.jsonl`, where `<folder>` is the step's result folder and `<stamp>`, in the path of `<file>`, is the part before the first `-` of the newest run id in that folder's runs.jsonl (an older id there is a reused run).

**E7.** Replace
> The full rows die with the container too: on `prices not sent (...)` run the command that line prints before the session ends (after a killed run: section 6, Price fields). Where the private repository is not attached, the report is written without amounts from the start: the output of `summarise.py` and the driver logs stay under copies_root, result.md gives ratios, and only files `run_share.py check` names no sum in are committed.

with
> The full rows die with the container too, and a step started with `<clean>` is not expected to send them itself: `gh`, which is asked whether the private repository is private, gets no GitHub token there (an estimate for a cloud host; on the owner's computer `gh` with no token and no login exits 4). So after each step the session attaches the private repository (add_repo tool, access push) and, before it ends, runs the command that the line `prices not sent (...)` prints, from the root of the clone, with `<path>` and without `<clean>`, until it prints `sent: 1 file` (after a killed step: section 6, Price fields). The setting comes from the environment's setup script (forge/docs/spend-devices.md, Cloud sessions). Where there is no setting or the repository cannot be attached, the report is written without amounts from the start: the output of `summarise.py` and the driver logs stay under copies_root, result.md gives ratios, and a file is committed only when `python -B measure/tools/run_share.py strip <its folder> --dry` names no sum in it (`run_share.py check` reads only files git already knows, so a new file passes it unread).

**E8.** Replace
> let the running seeded.py step finish (status: `finished`);

with
> let the running seeded.py step finish (its process has ended; status says `finished` earlier, while the step still sends its prices, up to about 20 minutes);

## Spot-checks

- "A failed send changes no exit": reproduced with no setting, a refused connection to 127.0.0.1 and a held lock: exit 0 and `written:` each time.
- "`HEAD_DIGEST`, `ROLE_DIGEST` and the drop list unchanged": no changed line defines them; one context line of a test names the first.
- "one writer": grep of `append(`, `put_file(`, `ex.out` in seeded.py; no other writer of a row.

## Trail

- Read: the spec whole; the three commits; run_share.py whole; seeded.py 640-860, 1036-1062, 1395-1660; both scripts, run_exam.py; spend_share.py to `share`; EXAMS.md Parts A and B and 10.5; TESTING.md item 5; critic rules.
- Control: `pytest measure/tests/test_seeded.py -k "priced_step or cut_form or price_fields or launch_through_arm or two_repetitions or unmeasured_catch_is_not"`: 18 passed in 36.74s.
- Probes, `mutate_once.py` on a clean scratch clone of the head, test `test_a_priced_step_ends_the_same_with_or_without_the_send`, `git status` empty after each:
  1. `append` writes the row uncut: 3 of 3 rows FAILED by assertion;
  2. `except Exception` narrowed to the refusal: `outcome: killed`;
  3. the private name built from the stamp, not the folder: FAILED by assertion.
  For 1 and 3 my own filter cut the runner's `outcome:` line; the FAILED lines above are what I saw.
- Not attached, and asked for: the builder's DoD tail and the CI run.
- Not done: nothing was sent to a real remote, no `claude` was launched, the setting file was not opened; every run had an empty home folder. Nothing was written in the reviewed worktree.
