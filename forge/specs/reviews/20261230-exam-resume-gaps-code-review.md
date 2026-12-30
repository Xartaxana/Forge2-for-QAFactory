# t-11673ZSB: code review of w/t-11671ZSB (L-687VTL), c11a908f9..a303ac7c3

verdict: fit_with_fixes
blocking the merge: 0; to fix in this round, before the merge: 6 (F1 to F6)

The five named gaps are closed. What is left is the same class on other axes (F1, F3, F4), one regression of a known CI flake (F2), one untested clause (F5) and a page (F6). One patch at the end holds all six; it applies to a303ac7c3 with `git apply`.

## Findings

F1. **A resume still launches every carried run again with no word when something other than the judge changed** (money path; `seeded.py::reusable`, `::arm_rows`). `reusable` compares the whole fingerprint, the key and the judge head; `resume_why` checks only model, role and judge. Run at a303ac7c3, a cut folder with two finished `new` runs, then `--resume`: nothing changed -> 0 launches; harness version changed -> exit 0, launches `new, judge, new, judge`; effort changed -> the same; key changed -> the same; no line says so. A harness that updates itself during the hours a limit lasts is the likely case. Standing in main, but it is the dispatch's sibling line. Patch: `check_drift` refuses before any launch when no finished `new` run has the step's harness, effort, launch row, export tree and gateway; a folder with some matching runs is still taken; a task none of whose runs can be taken gets a `resume:` line.

F2. **The scrubbed environment brings back the detached git maintenance that t-11066XHI removed from the tests** (`arm.py::git`, `seeded.py::snapshot`; regression of this diff). `measure/tests/conftest.py` sets `maintenance.auto=false` through `GIT_CONFIG_*`; `genv()` drops it. That record (forge/specs/20261225-ci-speed-lead-decisions.md) allowed `genv` callers because none of them commits; these two do. Measured by trace2, one `snapshot` plus one `arm.git commit --amend` under conftest's setting: maintenance children 0 at c11a908f9, 2 at a303ac7c3, 0 with the patch. Failure scenario: `.git/objects/maintenance.lock` met by a copy, `gc --prune` or tree deletion, red once in several CI runs. Patch: both commits pass the two settings by `-c`.

F3. **Three roads still hand the caller's `GIT_DIR` on, though a303ac7c3 says "every child that may ask git"** (`arm.py::run_cmd`, `::child_env`, `::arm_env`). Run with `GIT_DIR` set to a missing path: `run_cmd(["git","rev-parse","HEAD"], repo)` -> 128; `arm_env` keeps `GIT_DIR`, and `sh(..., env)` with it -> 128. These start the examinee, the judge, the factory's install and the prepared harness, whose own git commands would act on the caller's repository. Patch: the first two take `HIO.genv()`; `arm_env` drops the repository-aiming names only and lists them in `env_dropped`, keeping `GIT_CONFIG_*` (t-10350PGG F1, pinned in test_score.py).

F4. **resumed.txt has two readers, and the old one is permissive** (`seeded.py::resume_why`, the "already resumed" scan). Run: another folder's resumed.txt holding byte 0xff -> `UnicodeDecodeError` traceback; by reading, an empty or garbled one passes, so one cut can be resumed twice and paid twice. The builder named it and left it. Patch: one reader, `resumed_name`, for both; an unreadable file refuses and names itself.

F5. **"A judge row with no fingerprint is not counted" has no row** (`seeded.py::judge_why`). The mutant dropping that condition survived the one row I ran it on (Probe); no resume row in the file builds such a judge row (read). Patch: two lines in `test_a_dated_id_and_a_chain_of_two_judges`; that they kill the mutant is traced, not run.

F6. **`docs: none` over changed refusals** (measure/seeded/EXAMS.md, bullet Command, lists what `--resume` refuses). The chain and the unreadable link are not there. Patch: the sentence, with F1's and F4's refusals.

## Edges

- edge 1: fit -- another judge id in the second or third link is refused before a launch (row `[True]`, probe 2); gone, empty, non-UTF-8, a path and a loop are refused; order does not matter, ids are a set; `base` binds the set. A loop not through the first folder: read, `links` holds every link. The scan beside it: F4.
- edge 2: fit -- no judge row: taken; one version throughout: taken. The committed real folders under main-codex-sol-20261226 and main-codex-terra-20261225 (8 cut or resumed, chains of up to 3) all read clean with their own judge id. No fingerprint: right, untested (F5).
- edge 3: fit -- followed: refused with `opus`, then `launch.judge_model` set to the named id, same command: exit 0, 0 launches.
- edge 4: fit -- `claude-opus-5-6`, a dated id and `claude-opus-5-6[1m]` -> opus; `claude-opus`, `claude-opus-`, `claude-opus-mini-5`, `claude-opus-latest`, `gpt-6-luna` -> themselves, refused by the probe. A hyphenated family could not resolve before either; arms.yaml has none. An endpoints id never reaches it from `served_model`. Callers: `served_model`, `same_model`; the six bounds are family names.
- edge 5: fit -- plain, padded and CRLF JSON pass. A stream, a warning line and a BOM gave no models before too. Newly refused: NaN and any doubled key, which collect refuses as well.
- edge 6: fit_with_fixes -- F2, F3. No key.yaml names a `GIT_` variable; no refs/replace here. A copy of measure/tools alone already failed on `chat_gateway`; it now needs forge/hooks too, and no such copy was found in the tests or package lists.
- edge 7: fit -- the fingerprint does not change (`tree` is the export sha), so runs from before and after mix on resume and reuse. Harmless on today's data: both forge 2 pins of arms.yaml give the same file list with and without `-f` (162 and 6120), under this machine's ignore settings. The `old` arm's overlay was not measured.
- siblings: fit_with_fixes -- F1, F4.

## Standing questions

- Q1 spec fit: fit. Q2 silent points: fit, the safe way (two ids: no door). Q3 seams: fit, additive; `arm.git` lost its unused `env`.
- Q4 class completeness: fit_with_fixes -- axes walked: what changed between cut and resume, every reader of resumed.txt, every subprocess call in measure/tools, every reader of raw.txt; F1, F3, F4.
- Q5 tests: fit_with_fixes -- F5; the chain row kills a two-link reader; no duplicate row found.
- Q6 duplication and consistency: fit_with_fixes -- F4 (two readers); `genv` is reused rightly.
- Q7 code quality: none found: every new function read, none over 60 lines or 3 levels.
- Q8 CRLF: fit. Q9 ratchet rows: none in the diff. Q10 architecture, variety: fit, no frame invariant touched (the tool serves no project). Q11: fit. Q12 one road: fit.
- factory node, otherwise: n/a -- an exam tool of the forge.
- replacement texts: F1 to F6 re-read; not re-read: none. Traced inputs: unchanged resume, harness, effort, key, unreadable neighbour, door, `GIT_DIR` set. Not tried by a run: a folder with two harness versions, a gateway row.

## Needed before the accept

The builder's layer is of 6c7778f3e; none is attached for a303ac7c3, and the branch has no CI run. The patch was not put through the ratchets.

## Probe

Runner mutate_once.py, clean clone at a303ac7c3; control `-k "resume or family or probe or snapshot or git or dated"`: 39 passed.
1. judge_why without the fingerprint condition, on `test_resume_of_a_cut_with_no_measured_new_run`: survived (F5).
2. `links` -> `links[:2]`, on `test_resume_reads_the_judges_of_the_whole_chain`: killed (1 failed, 1 passed).
3. strict_loads removed: invalid, I named a test that does not exist; not repeated (cap of three).

## Trail

Read: the diff; seeded.py and arm.py by symbol; hio.py, _io.py::genv; EXAMS.md bullets; the README rows; specs 20261226-exam-model-family (part 5), 20261225-seeded-limit-resume, 20261224-codex-exam-adapter (G12). Every launch was a stand-in.
With the patch, in a clone: test_seeded.py `429 passed`; test_arm_prepare.py `3 failed, 161 passed, 1 skipped`, the three known reds; test_score.py `-k "env or git or launch or prepare or drop"` `1 failed, 60 passed`, the known dry-run red. `git apply --check` on a303ac7c3: applies, no CR.

## Patch (F1 to F6)

F1: `check_drift`, `arm_rows`, `run`. F2: `snapshot`, `arm.py::git`. F3: `GIT_AIM`, `child_env`, `run_cmd`, `arm_env`. F4: `resumed_name`, `resume_chain`, `resume_why`. F5 and rows for F1, F3, F4: test_seeded.py. F6: EXAMS.md.

```diff
diff --git a/measure/seeded/EXAMS.md b/measure/seeded/EXAMS.md
index cb5dcca3d..3b9f2bb7c 100644
--- a/measure/seeded/EXAMS.md
+++ b/measure/seeded/EXAMS.md
@@ -110,7 +110,7 @@ When and why: run the single exam when forge/calibration.md calls for it (a role
 
 The protocol of the regular exam is Part B steps 3 to 5; the rules every run obeys:
 
-- **Command.** `python -B <task worktree>/measure/tools/seeded.py run --set <set> [--role <role>] [--model <id>] [--arm <id>]... [--repeat N] [--resume <result folder>] [--root D]` from a forge 2 tree. A set is a `sets` row of sets.yaml (the regular exam: `main`, 49 tasks of the six folders, listed in its `tasks` field; `positive`, 15 tasks; `all`, the 62 tasks of the exam of 02.12.2026, kept as its record) or one folder under `measure/seeded/forge/`; tasks: every task of the set; rules: the role's (W-257); `--role` defaults to the folder's name for a one-folder set, else it is required. A task id is `<folder>/<task>`. The model is `--model`, else the role's `bound` in `measure/seeded/forge/sets.yaml`, else the arms rows' model, a family of arms.yaml `launch.family_names` or an exact id, printed as `model: <exact id> (<source>)` or, for a family, `model: <exact id> (<source> <family>)`. A family is resolved once per step, after the free checks and before the first launch, by one short `judge_command` call, to the one id of it the harness reports (grammar `<vendor>-<family>-<version>`; an id of another grammar is refused). A probe error, no id of the family or several refuse the step with no result folder; a probe that exits on a `limit_exit` prints `cut by a limit before any launch:` and exits 3. Exact ids and `endpoints` models pass unprobed. The probe's files stay under copies_root: its `collected.json` holds its tokens and `harness_cost` but no `price`, so status.py's total does not count it. Each run is its own result folder. It builds the trees, launches through `measure/tools/arm.py`, judges and writes score rows. A step a limit cut (arms.yaml `limit_exit`: an exit or a list of them, a model's `endpoints` row's own key first) writes `cut.txt` in place of `finished.txt` and exits 3. `--resume <its folder>` reuses that folder's finished `new` runs, and the new folder's `resumed.txt` names the folder. It refuses a folder holding `finished.txt` or no `cut.txt`, one already resumed, one holding no `new` run, another model's or role's folder, one whose runs or judges ran on another id than the step's, and a step that runs no `new` arm.
+- **Command.** `python -B <task worktree>/measure/tools/seeded.py run --set <set> [--role <role>] [--model <id>] [--arm <id>]... [--repeat N] [--resume <result folder>] [--root D]` from a forge 2 tree. A set is a `sets` row of sets.yaml (the regular exam: `main`, 49 tasks of the six folders, listed in its `tasks` field; `positive`, 15 tasks; `all`, the 62 tasks of the exam of 02.12.2026, kept as its record) or one folder under `measure/seeded/forge/`; tasks: every task of the set; rules: the role's (W-257); `--role` defaults to the folder's name for a one-folder set, else it is required. A task id is `<folder>/<task>`. The model is `--model`, else the role's `bound` in `measure/seeded/forge/sets.yaml`, else the arms rows' model, a family of arms.yaml `launch.family_names` or an exact id, printed as `model: <exact id> (<source>)` or, for a family, `model: <exact id> (<source> <family>)`. A family is resolved once per step, after the free checks and before the first launch, by one short `judge_command` call, to the one id of it the harness reports (grammar `<vendor>-<family>-<version>`; an id of another grammar is refused). A probe error, no id of the family or several refuse the step with no result folder; a probe that exits on a `limit_exit` prints `cut by a limit before any launch:` and exits 3. Exact ids and `endpoints` models pass unprobed. The probe's files stay under copies_root: its `collected.json` holds its tokens and `harness_cost` but no `price`, so status.py's total does not count it. Each run is its own result folder. It builds the trees, launches through `measure/tools/arm.py`, judges and writes score rows. A step a limit cut (arms.yaml `limit_exit`: an exit or a list of them, a model's `endpoints` row's own key first) writes `cut.txt` in place of `finished.txt` and exits 3. `--resume <its folder>` reuses that folder's finished `new` runs, and the new folder's `resumed.txt` names the folder. It refuses a folder holding `finished.txt` or no `cut.txt`, one already resumed, one holding no `new` run, another model's or role's folder, one whose runs or judges (its own or those of any folder it resumed, by `resumed.txt`) ran on another id than the step's, one whose finished `new` runs all differ from the step in harness version, effort, launch row, export tree or gateway, any folder while a `resumed.txt` of its chain or set cannot be read, and a step that runs no `new` arm. A task none of whose finished `new` runs can be taken (another fingerprint, key or judge head, or a failed judge) is launched again with a `resume:` line.
 - **The positive set** (`--set positive`, L-107, W-298): the 15 tasks every participant solved in every run of both exams of 02.12.2026 with no false alarm on their intact passages. Run it when a new model or harness enters and after every third `main` exam; a miss there is an alarm, not a ranking.
 - **The Lead set** (`--set lead`): the Lead has no agent file, so an arm row's `role_from` (role -> path in that row's source; new `forge/COORDINATOR.md`, old `COORDINATOR.md`) builds `.claude/agents/lead.md`: front matter (no `model:`), then the file's bytes, or the row's `body` (bare). `role_from` wins over an agent file of the same role; an absent path or an empty file is refused.
 - **One effort (W-363, L-137).** Compared models run at one effort, read from arms.yaml `launch.effort` (flag `--effort`, in `command` and `judge_command`); `launch.effort_levels` lists the allowed levels (`claude --help` 2.1.341) and load refuses any other; reuse refuses a row at another effort, and the snapshot line prints the efforts of the table's runs (one line). The flag is the only source: shape_role drops a front-matter `effort:` line and arm.py::run_cmd removes CLAUDE_CODE_EFFORT_LEVEL and CLAUDE_EFFORT from the child env. The prepared road (`arm.py launch --prepared`) holds the same value: read from the same row at `prepare`, passed by the flag, kept in the fingerprint, both variables dropped (L-578PUV).
diff --git a/measure/tests/test_seeded.py b/measure/tests/test_seeded.py
index be70d7bf7..3995a9559 100644
--- a/measure/tests/test_seeded.py
+++ b/measure/tests/test_seeded.py
@@ -1869,6 +1869,8 @@ def test_git_children_drop_the_callers_git_variables(world, monkeypatch, tmp_pat
     repo = world[1]["export"]["repo"]
     assert seeded.git(repo, "rev-parse", "HEAD").returncode == seeded.arm.git(["rev-parse", "HEAD"], repo)[0] == 0
     assert seeded.arm.sh(["git", "rev-parse", "HEAD"], repo)[0] == 0 and seeded.run_check(["git", "rev-parse", "HEAD"], repo) == "missed"
+    assert seeded.arm.run_cmd(["git", "rev-parse", "HEAD"], repo)[0] == 0 and "GIT_DIR" in seeded.arm.arm_env(os.environ)[1]
+    assert "GIT_DIR" not in seeded.arm.child_env({"env": {}, "unset": []})[0]
 
 
 def test_snapshot_commits_an_ignored_file(tmp_path):  # expected from: edge 8
@@ -1885,3 +1887,22 @@ def test_a_dated_id_and_a_chain_of_two_judges(tmp_path):  # expected from: edges
     rows = "".join(json.dumps({"arm": "judge", "fingerprint": {"model": m}}) + "\n" for m in ("a", "b"))
     seeded.put_file(str(tmp_path), "runs.jsonl", rows.encode())
     assert "judge_model" not in seeded.judge_why(str(tmp_path), str(tmp_path), "b")
+    seeded.put_file(str(tmp_path), "runs.jsonl", b'{"arm": "judge"}\n')  # a judge row with no id is not counted (F5)
+    assert seeded.judge_why(str(tmp_path), str(tmp_path), "b") is None
+
+
+@pytest.mark.parametrize("name,word,code,said", [  # expected from: L-687VTL's class, no carried run is launched again with no word
+    ("harness", None, 2, "have another harness than this step"), ("effort", None, 2, "have another effort than this step"),
+    ("key", None, 0, "resume: critic/T1: 2 finished new run(s) not taken"), ("other", b"\xff", 2, "names no result folder; restore it")])
+def test_resume_says_what_it_would_launch_again(world, monkeypatch, capsys, name, word, code, said):
+    root, cut = cut_run(world, monkeypatch, "resume drift " + name)
+    launch = dict(world[1]["launch"], **({"effort": "high"} if name == "effort" else {}))
+    lay(world[0], dict(world[1], launch=launch), key=dict(KEY, canary=KEY["canary"] + "x") if name == "key" else KEY, name="resume drift " + name)
+    if name == "harness":
+        monkeypatch.setattr(arm, "run_cmd", lambda argv, cwd, env=None: (0, "fixture 2") if "-c" in argv else fake_cmd(argv, cwd))
+    if word:
+        shutil.copytree(cut, cut + "-7")
+        seeded.put_file(cut + "-7", "resumed.txt", word)
+    capsys.readouterr()
+    assert seeded.main(["run", "--set", "critic", "--root", root, "--arm", "new", "--resume", cut]) == code
+    assert said in capsys.readouterr().out
diff --git a/measure/tools/arm.py b/measure/tools/arm.py
index 2866a368d..03d57d951 100644
--- a/measure/tools/arm.py
+++ b/measure/tools/arm.py
@@ -91,6 +91,8 @@ ENTRY_MARK = "(light-factory entry)"  # the end of the entry line register --pri
 PKG = ".light-factory"
 # plan decision 4 names these three; a wider regex dropped GIT_CONFIG_KEY_n and broke git (t-10350PGG review F1)
 SECRETISH = ("GH_TOKEN", "GITHUB_TOKEN", "CLOUDSDK_AUTH_ACCESS_TOKEN")
+# the names that aim a git child at the caller's repository; GIT_CONFIG_* stay (t-10350PGG F1)
+GIT_AIM = ("GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_NAMESPACE", "GIT_PREFIX")
 ENV_KEEP = ("FACTORY_MODE",)
 EFFORT_ENV = ("CLAUDE_CODE_EFFORT_LEVEL", "CLAUDE_EFFORT")  # W-363: the --effort flag is the only effort source
 FENCE, COMMON = "```text", "Project knowledge: verify observations"  # the cut of `knowledge list` (spec F4)
@@ -350,7 +352,7 @@ def child_env(spec):
             return None, why
         values[name] = value
     gone = {n.upper() for n in spec["unset"]}
-    return {**{k: v for k, v in os.environ.items() if k.upper() not in gone}, **values}, None
+    return {**{k: v for k, v in HIO.genv().items() if k.upper() not in gone}, **values}, None
 
 
 def shape_why(shape):
@@ -408,9 +410,9 @@ def effort_why(launch):
 
 
 def run_cmd(argv, cwd, env=None):
-    """(exit code, stdout text), or (None, why) when the process cannot start. env None: the parent's (version, judge)."""
+    """(exit code, stdout text), or (None, why) when the process cannot start. env None: the parent's less GIT_* (version, judge, an arm with no `env`)."""
     try:
-        env = without_effort(os.environ if env is None else env)
+        env = without_effort(HIO.genv() if env is None else env)
         done = subprocess.run(argv, cwd=cwd, capture_output=True, stdin=subprocess.DEVNULL, env=env)
     except OSError as exc:
         return None, "cannot start (%s)" % (exc.strerror or type(exc).__name__)
@@ -737,7 +739,8 @@ def collect(a):
 # --- prepare (C0-4, thin pass: arms `free` and `free+factory`) ---
 def git(args, cwd):
     # an inherited GIT_DIR or GIT_INDEX_FILE aims the command at the caller's repository
-    done = subprocess.run(["git", "-c", "user.name=prepare", "-c", "user.email=prepare@local"] + args, cwd=cwd,
+    # no detached maintenance after a commit: it writes in .git while the copy is read, packed or deleted (t-11066XHI)
+    done = subprocess.run(["git", "-c", "maintenance.auto=false", "-c", "gc.auto=0", "-c", "user.name=prepare", "-c", "user.email=prepare@local"] + args, cwd=cwd,
                           capture_output=True, stdin=subprocess.DEVNULL, env=HIO.genv())
     return done.returncode, done.stdout.decode("utf-8", "replace")
 
@@ -772,8 +775,8 @@ def tree_sha(path):
 
 
 def arm_env(environ):
-    """(env, dropped names): exactly the names of SECRETISH are dropped (plan decision 4), every other variable passes."""
-    keep = {k: v for k, v in environ.items() if k not in SECRETISH}
+    """(env, dropped names): exactly the names of SECRETISH (plan decision 4) and GIT_AIM are dropped, every other variable passes."""
+    keep = {k: v for k, v in environ.items() if k not in SECRETISH + GIT_AIM}
     return keep, sorted(set(environ) - set(keep))
 
 
diff --git a/measure/tools/seeded.py b/measure/tools/seeded.py
index 0d99f1584..43e5d64ca 100644
--- a/measure/tools/seeded.py
+++ b/measure/tools/seeded.py
@@ -531,7 +531,8 @@ def copy_task(task_dir, dest):
 def snapshot(dest):
     """A fresh one-commit repo: the export carries no history (c2: history carries keys). Added with -f: a file of the
     arm that an ignore rule covers is part of the tree."""
-    commit = ("-c", "user.name=seeded", "-c", "user.email=seeded@invalid", "-c", "commit.gpgsign=false", "commit", "-q",
+    commit = ("-c", "user.name=seeded", "-c", "user.email=seeded@invalid", "-c", "commit.gpgsign=false",
+              "-c", "maintenance.auto=false", "-c", "gc.auto=0", "commit", "-q",
               "--no-verify", "--allow-empty", "-m", "arm tree")
     for args in (("init", "-q"), ("add", "-A", "-f"), commit):
         if git(dest, *args).returncode:
@@ -668,19 +669,27 @@ def fingerprint_ids(rows):
     return sorted({r.get("fingerprint", {}).get("model") or "none" for r in rows})
 
 
+def resumed_name(folder):
+    """The folder name in `folder`'s resumed.txt; None: it resumed none; "": the file names no result folder."""
+    here = os.path.join(folder, RESUMED)
+    if not os.path.lexists(here):
+        return None
+    try:
+        name = raw(here).decode("utf-8").strip()
+    except (OSError, UnicodeDecodeError):
+        return ""
+    return name if DAY.fullmatch(name) else ""
+
+
 def resume_chain(base, folder):
     """(the cut folder and every folder it resumed, by resumed.txt, to the first one; why a link is unreadable or None).
     A name is a day folder of `base` or nothing is read."""
     links = [folder]
     while True:
-        here = os.path.join(links[-1], RESUMED)
-        if not os.path.lexists(here):
+        name = resumed_name(links[-1])
+        if name is None:
             return links, None
-        try:
-            name = raw(here).decode("utf-8").strip()
-        except (OSError, UnicodeDecodeError):
-            name = ""
-        why = ("names no result folder" if not DAY.fullmatch(name)
+        why = ("names no result folder" if not name
                else "names %s: a loop" % name if name in [os.path.basename(f) for f in links]
                else None if os.path.isfile(os.path.join(base, name, "runs.jsonl"))
                else "names %s, which is gone or holds no runs.jsonl" % name)
@@ -710,8 +719,11 @@ def resume_why(base, folder, models, roles, judge):
     row with no fingerprint is not counted: its run is never reused anyway. An earlier resume is read from resumed.txt: a resumed folder may have given no new run to the one that resumed it."""
     own = os.path.basename(folder)
     for day in days_of(base):
-        if day != own and text_at(os.path.join(base, day, RESUMED)).strip() == own:
+        name = resumed_name(os.path.join(base, day)) if day != own else None
+        if name == own:
             return "already resumed in %s/%s" % (os.path.basename(base), day)
+        if name == "":
+            return "perhaps already resumed: %s/%s/%s names no result folder; restore it" % (os.path.basename(base), day, RESUMED)
     runs = read_jsonl(os.path.join(folder, "runs.jsonl"))
     armed = fingerprint_ids(r for r in runs if r["arm"] != "judge")
     if set(armed) - set(models) \
@@ -740,6 +752,19 @@ def resume_runs(root, name, value, doc, role, model, arms):
     return tuple(r["run"] for r in read_jsonl(os.path.join(folder, "runs.jsonl"))), os.path.basename(folder)
 
 
+def check_drift(ex, value, model):
+    """--resume: when no finished new run has this step's harness, effort, launch, tree and endpoint, all would be launched
+    again with no word: refused before any launch. A mixed folder (the harness updated mid-step) and a task's own fields are
+    arm_rows' line."""
+    spec = spec_for(ex, model, "resume", CANDIDATE, {"tree": ex.doc["export"]["sha"], "task": "", "rules_bundle": ""}, "command")
+    step = arm.fingerprint(spec, arm.harness_version(spec, ex.root))
+    fields = [arm.compare(r["fingerprint"], step, ("task", "rules_bundle")) for r in (ex.prior[0][rid] for rid in ex.resume)
+              if r["arm"] == CANDIDATE and r["status"] == "measured"]
+    if fields and None not in fields:
+        raise Refuse("--resume %r: its finished new runs have another %s than this step: all would be launched again; without --resume every new run is launched"
+                     % (value, " and ".join(sorted(set(fields)))))
+
+
 def limit_exit(launch, model):
     """The harness's exits on a limit for this model, its endpoint row's key first, else the launch row's; (): none named."""
     value = launch.get("endpoints", {}).get(model, {}).get("limit_exit", launch.get("limit_exit", []))
@@ -1299,7 +1324,12 @@ def arm_rows(ex, task, row):
     built = fresh(ex, task, row)
     probe = call_arm(spec_for(ex, row["model"], built[0], row["id"], built[2], "command", built_role(row, ex.role)), built[1],
                      side(ex, "probe", built[0]), dry=True)
-    return reuse(ex, task, row, probe.get("fingerprint")) or run_once(ex, task, row, built)
+    kept = reuse(ex, task, row, probe.get("fingerprint"))
+    lost = [] if kept or row["id"] != CANDIDATE else [r for r in (ex.prior[0][rid] for rid in ex.resume)
+                                                      if (r["arm"], r.get("task"), r["status"]) == (CANDIDATE, task, "measured")]
+    if lost:
+        print("resume: %s: %d finished new run(s) not taken (their fingerprint, key or judge head differs, or a judge failed): launched again" % (task, len(lost)))
+    return kept or run_once(ex, task, row, built)
 
 
 def repeated(ex, task, row, scores):
@@ -1519,6 +1549,8 @@ def run(a):
     ex.resume, ex.resumed = resume_runs(a.root, name, a.resume, doc, role, model, [r["id"] for r in rows])
     ex.limits = limit_exit(doc["launch"], model)
     ex.endpoint = endpoint_check(doc, model)  # a refusal here leaves no result folder
+    if ex.resumed:
+        check_drift(ex, a.resume, model)
     ex.out = claim_dir(os.path.join(a.root, RUNS_REL, name), ex.stamp[:8])  # claimed by creating it, after every refusal
     ex.repeat = a.repeat
     put_file(ex.out, "residual.txt", doc["launch"]["residual"].encode("utf-8") + b"\n")  # score reads it here (R1)
```
