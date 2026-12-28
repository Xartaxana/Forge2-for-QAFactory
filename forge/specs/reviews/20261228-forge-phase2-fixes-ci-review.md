# Critic's verdict: the CI and ratchet fixes of phase 2 (t-11422ZSB)

Reviewed: `0ab61d07b` over `373eab6fd` (task t-11418ZSB, L-705ZSB). No product file changed, nothing committed.

**Verdict: blocker**, failure_class: capability. Findings 1 and 2 block. The patch below closes 1 to 5; with it the verdict is fit.

## Verdict lines

- item 1, first push: fit_with_fixes -- the whole history is scanned in both workflows; an empty `before` on a push stays narrow (finding 4)
- item 2, feeds: blocker -- on a root commit a row that could be judged is printed `ok` unjudged (finding 2)
- item 3, concurrency group: fit -- `forge-ci-pr-<n>` and `forge-ci-run-<id>` in both files, held equal by a row of test_home.py
- item 4, mended list: blocker -- a mended list empties, and so does the list of a scanner whose folder moved (finding 1)
- item 5, doors by kind: fit_with_fixes -- the tools are right; a skill still offers a D-n that is refused (finding 3)
- edge 1: fit -- the root commit's value is found, `whole=1`, `{base}` stays the tip's parent
- edge 2: fit -- old and new give the same base, range and verdict on every event of the edge; see "The builder's three statements"
- edge 3: fit -- matrix output, job variable and row agree in both workflows; by hand `1` widens the range, `0`, `true` and empty change nothing, and no child process inherits it
- edge 4: blocker -- finding 2
- edge 5: blocker -- finding 1
- edge 6: fit_with_fixes -- finding 3
- edge 7: fit -- one unasked change: `updated: 2 stale allow rows removed` lost the word `allow`; no reader of that text was found, no fix asked
- Q1 fit to the spec: blocker -- findings 1 and 2
- Q2 silent points: fit_with_fixes -- finding 4
- Q4 class: fit_with_fixes -- the second writer of lists (`suppress_ratchet.py::update_with_record`) has the hole of finding 1
- Q5 tests: fit_with_fixes -- three mutants killed; the feed row pins the wrong outcome of finding 2; no row for a moved folder
- Q6 DUPLICATION AND CONSISTENCY: none found: grepped `judge_list`, `ratchet-raise`, `W-n | D-n` over forge/tools, forge/hooks, .claude
- Q7 CODE QUALITY: none found: read every changed function; none is long or deep
- Q9 ratchet rows: none raised; `size_ratchet.py` and `rule_cuts.py` green against the parent
- Q10 architecture: fit -- one writer (matrix) and one reader (`fill`) of the new variable
- Q3, Q8, Q11, Q12: fit -- additive, LF kept, no judgment in code, the two workflows carry the same lines
- factory lines of ROLES.md: not applicable, no `factory/` file in the diff
- class completeness: list writers walked (lint, clone, crap, suppress, vulture, ties, universality by code, refs); feed parts walked (`before`, `run`, `after`, `command`, both own commands)

## Findings

1. **blocks** -- `forge/tools/ratchets.py::judge_list`, `::conclude`; `forge/tools/suppress_ratchet.py::update_with_record`. A scanner that looked at nothing empties the list.
   - Input: a project with the code row `app` and a list with rows; the folder `app` is renamed to `src`, the row is not. The plain run refuses and itself prints the door `--update --record <W-n | D-n>`. The Lead follows it.
   - Outcome: exit 0, `updated: 2 stale rows removed`, 0 rows left. The next run is green and `src` is judged by nobody. Measured on lint, clone, crap, suppress and vulture. `project.py check` prints `not there: app` and stays green.
   - Before the diff the first three refused. Suppress and vulture had the hole already, but the new door now sends people to it.
   - The guard asks for files in scope and none read; a moved folder gives none in scope. Lint also reads the tests folder, so a count of files is not enough.
   - Fix: one function, `emptying`, for all list tools. A folder of the key `code` that is not there, or no file read, is refused with a door of its own.

2. **blocks** -- `forge/tools/ci.py::close_feed`, `::open_feeds`. On a root commit a row that has a command of its own is not run and is printed `ok`.
   - Input: the feed's `run` holds `{base}`; the receiver's own command exits 6; the root commit, on Actions. This is the builder's own new test row.
   - Outcome: `ok   b`, exit 0. Before the diff `b` ran its own command and was red.
   - The other side of the same fault, there before the diff: `{base}` in the feed's `after` or `command` gives `FAIL b (exit 3)` on a root commit, a false red.
   - Fix: on the first commit a feed any command of which holds `{base}` is not taken, as when its `before` fails: each row runs its own command. One rule replaces the special case in `close_feed`.
   - No shipped row has such a feed, so no project meets it today. It blocks because edge 4 names it.

3. fix before merge -- `.claude/skills/boot-diet/SKILL.md`, "The order of moves". It offers `ratchet-raise: budgets.json <row> -- <W-n | D-n>`. `size_ratchet.py::raised` takes the kind `word` alone, so a D-n is refused. Fix: `<W-n>`. `rule_cuts.py` pairs the changed line by itself (0.96) and needs no commit line.

4. fix before merge -- `forge/tools/ci.py::whole_history`. A push whose `before` is empty is scanned from the tip's parent: the root's value goes unreported, exit 0. Item 1 says that a state that cannot be told takes the wider scan. GitHub is documented to send zeros there, so this is a guard, not a met case. Fix: on a push, empty counts as zeros; a hand start stays narrow.

5. fix before merge -- `forge/tools/refs.py::named_judge`. With its last finding mended, a list of `refs.json` answers `scanner found nothing (1 rows)` and names no way out. Fix: name the way that works, deleting the rows by hand, only when files were scanned.

## The builder's three statements

1. **`main` pushed while another branch is already the default: a real hole, small.** Measured: `w/x` is the default, `main` is pushed at the same tip; base is the tip's parent, the root's value is not reported, the job is green. A project meets it when its first push is a work branch. The dispatch's edge 2 orders this behaviour, so it is no fault of the diff. `ci.py` cannot tell it from a release branch born at main's tip without naming branches. I propose a sentence on the page of the checks, not code (text below).
   - A forced push has the same hole and is likelier: a repository created on GitHub with a README, then `git push --force`. The old commit is not in the clone, so only the last commit is scanned; measured, green. Edge 2 orders this too. Question 1 is the Lead's.
2. **GitHub's values are read, not measured: no hole for the secret check.** If the default branch in the event is empty or names a branch that is not there, no base resolves and the whole history is scanned; both measured. The rows with `{base}` are then red on a history of several commits, as before the diff. An event or a ref that is not told also takes the wider scan.
3. **Suppress, vulture and ties write their own way: the class "cannot be emptied" does not stand there.** All three empty by `--update --record`; measured. What stands in suppress and vulture is the opposite fault, finding 1. Ties refuses an empty scope by itself (`no general file`). The lists of `refs.json` are emptied by hand; measured on `legacy`. They lacked only the door, finding 5.

## Seam and class notes

- In the patch a folder that is gone for good has a way out: the rows are deleted by hand, then the plain run asks for the `clear` line; with it, exit 0. Measured.
- The patch refuses to empty a list while any folder of the tool's code rows is absent, also one that never held a listed fault. This errs to the refusal, and the refusal names the folder.
- Not covered by either version: files moved out of a folder that still stands. The recorded word answers for that.
- Sentence for the page of the checks, for the Lead at integration: "On GitHub the secret check reads the whole history once, on the first push of the default branch. Push `main` first: while another branch is the default, a first push of `main` is read only from where the two branches meet, and at the least its last commit."
- The builder's `similar:` and `friction:` lines and a red-before line were not in the dispatch, so they are not checked.

## Questions

1. Should a forced push of the default branch whose old commit is not in the clone also scan the whole history? I recommend yes: what was judged before cannot be told. It changes edge 2, so I left it out of the patch.

## Replacement texts

replacement texts: patch 1 to 5, the page sentence -- re-read; not re-read: none.

The patch was run in a clone. Inputs traced to the end: a mended list, a moved folder and a list emptied by hand; a feed with `{base}` in each of its parts and in neither, on a root commit, and in `run` on a later commit; a first push, a push with an empty `before`, a hand start.

```diff
diff --git a/.claude/skills/boot-diet/SKILL.md b/.claude/skills/boot-diet/SKILL.md
index 29ee74ea6..167adf648 100644
--- a/.claude/skills/boot-diet/SKILL.md
+++ b/.claude/skills/boot-diet/SKILL.md
@@ -15,7 +15,7 @@ triggers it and does not repeat its steps.
 
 - The order is strict: cheap reversible moves (moving content to its own carrier, deduplication) come BEFORE expensive irreversible ones (cutting into the operational homes: CLAUDE.md, forge/COORDINATOR.md, forge/BOOT.md, .claude/agents/*.md and any other file every session loads).
 - A breach never authorizes a cut: cutting or over-compressing a rule line to fit a ceiling is never the reaction without the owner's word; still breached after the reversible moves, the deep cuts go to the owner as an explicit decision (a work-list record `--for owner`, tool: `worklist.py`) and are never done unilaterally, because policy that is not loaded every session is silently skipped. (tool: forge/tools/rule_cuts.py, CI job `rule-cuts`, reds a cut sentence with no `rule-cut:`, `rule-reworded:` or `rule-to-code:` line; size_ratchet.py gates a raise of a ceiling)
-- The other road is a raise: a ceiling in forge/budgets.json or its twin in forge/project/ goes up only with a commit line `ratchet-raise: budgets.json <row> -- <W-n | D-n>` in the checked range whose id resolves to a record (forge/tools/ratchets.py judge_raises).
+- The other road is a raise: a ceiling in forge/budgets.json or its twin in forge/project/ goes up only with a commit line `ratchet-raise: budgets.json <row> -- <W-n>` in the checked range whose id resolves to a record of the owner's word (forge/tools/ratchets.py judge_raises).
 
 ## 1. Measure and diagnose
 
diff --git a/forge/tests/test_ratchets.py b/forge/tests/test_ratchets.py
index 4ed10cce9..239cee2c6 100644
--- a/forge/tests/test_ratchets.py
+++ b/forge/tests/test_ratchets.py
@@ -241,12 +241,15 @@ IDS = ["bakery/tools/x.py::UnusedImport:os", "bakery/tools/x.py::UnusedImport:re
     ("x = 1\n", "ok", {}, ["--update"], 2, "--update --record <W-n | D-n>", 2),
     ("x = 1\n", "ok", {}, ["--update", "--record", "W-1"], 0, "updated: 2 stale rows removed", 0),
     ("x = 1\n", "ok", {}, ["--update", "--record", "D-1"], 1, "cannot resolve D-1", 2),
+    (None, "ok", {}, ["--update", "--record", "W-1"], 2, "not there: bakery; door", 2),
 ])
 def test_list_rules(tmp_path, src, rows, basis, args, code, has, left):
-    root = world(tmp_path, {"bakery/tools/x.py": src, "forge/owner-words.yaml": '{"schema": "words/2", "records": [{"id": "W-1", "kind": "word"}]}'})
+    root = world(tmp_path, {"bakery/tools/x.py" if src else "moved/x.py": src or "x = 1\n", "forge/owner-words.yaml": '{"schema": "words/2", "records": [{"id": "W-1", "kind": "word"}]}'})
     path = "forge/baselines/lint.json"
     put(root, {path: json.dumps({"basis": dict(basis_of(lint), **basis), "rows": [
         {"id": i, "reason": "r"} if rows == "ok" else {"id": i} for i in IDS]})})
+    for folder in lint.SPEC.roots[0 if src else 1:]:  # basis_of loaded them; without a source the first, bakery, has moved
+        os.makedirs(os.path.join(root, folder), exist_ok=True)
     c, o = run(lint, root, *args)
     assert c == code and has in o and len(json.load(open(os.path.join(root, path), encoding="utf-8"))["rows"]) == left, o
 
@@ -572,7 +575,7 @@ def py(code, *args):
     (0, 0, 0, "", [], False, 1, ["FAIL a (exit 5)", "FAIL b (exit 6)"]),
     (1, 0, 0, "", ["--local"], True, 1, ["not run here: a", "FAIL b (exit 6)"]),
     (0, 0, 0, " {base}", [], True, 1, ["FAIL a (exit 3)", "FAIL b (exit 6)"]),  # a source that never ran
-    (0, 0, 0, " {base}", ["--head", "@c0"], True, 0, ["ok   a", "ok   b", "its source a was not judged"]),
+    (0, 0, 0, " {base}", ["--head", "@c0"], True, 1, ["feed not taken: a -> b (the first", "FAIL a (exit 5)", "FAIL b (exit 6)"]),
     (0, 0, 0, " {base}", ["--base", "@c1", "--head", "@c2"], True, 0, ["ok   a", "feed a -> b: after exit 0", "ok   b"]),
 ])
 def test_ci_feed(tmp_path, ci_repo, monkeypatch, capfd, before, run_, after, tail, args, actions, code, has):
@@ -647,7 +650,8 @@ def test_ci_matrix_first_parent(tmp_path, ci_repo, monkeypatch, actions, args, b
 @pytest.mark.parametrize("actions, event, ref, before, whole", [
     ("true", "push", "refs/heads/main", Z, True), ("true", "push", None, Z, True), ("true", None, "refs/heads/main", Z, True),
     ("true", "push", "refs/tags/v1", Z, False), ("true", "push", "refs/heads/release", Z, False),
-    ("true", "workflow_dispatch", "refs/heads/main", "", False), ("true", "pull_request", "refs/pull/1/merge", "@c2", False),
+    ("true", "push", "refs/heads/main", "", True), ("true", "workflow_dispatch", "refs/heads/main", "", False),
+    ("true", "pull_request", "refs/pull/1/merge", "@c2", False),
     ("true", "push", "refs/heads/main", "@c2", False), (None, "push", "refs/heads/main", Z, False),
 ])
 def test_ci_first_push(tmp_path, ci_repo, monkeypatch, actions, event, ref, before, whole):
diff --git a/forge/tools/ci.py b/forge/tools/ci.py
index c5228cd6f..c4950160c 100644
--- a/forge/tools/ci.py
+++ b/forge/tools/ci.py
@@ -14,8 +14,8 @@ when it does not resolve; matrix never does.
 
 Tokens {tests}, {base}, {head}, {range} are filled in the run path only ({tests}: the project data file's test folders); a token with no value is exit 3 (not judged here,
 red on Actions). The one exception is the first commit: with no base and a HEAD (or --head) that has no parent, a row whose
-command holds {base} prints `not judged: the first commit has no base` and ends with 0; a row it feeds says that its source was
-not judged. On the first push of the default branch matrix writes `whole=1`, which the workflow hands a job as
+command holds {base} prints `not judged: the first commit has no base` and ends with 0, and a feed whose commands hold {base} is
+not taken. On the first push of the default branch matrix writes `whole=1`, which the workflow hands a job as
 FORGE_WHOLE_HISTORY: {range} is then the head alone, its whole history; {base} is unchanged. Exit: 0 green, 1 a job failed (or the list rules broke), 2 cannot judge (the list absent or
 malformed, --only a word naming no built row or group, --head, or a given --base outside matrix, not a commit).
 The job ids, group names and commands live in the list only; this file names none of them.
@@ -216,9 +216,9 @@ def resolve_base(base, head, fallback):
 
 def whole_history(base, fallback):
     """True on the first push of the default branch, where no earlier run judged any commit under its tip: an Actions push
-    with an all-zero `before` to the branch the fallback names. What the runner does not tell (event, ref, branch name)
-    takes the wider scan. A v* tag, a release branch and a hand start are not it (L-443PGG: their history is main's)."""
-    if not on_actions() or not base or set(base) != {"0"}:
+    with an all-zero `before` to the branch the fallback names. What the runner does not tell (event, ref, `before`, branch
+    name) takes the wider scan. A v* tag, a release branch and a hand start are not it (L-443PGG: their history is main's)."""
+    if not on_actions() or set(base or "0") != {"0"}:
         return False
     event, ref = os.environ.get("GITHUB_EVENT_NAME"), os.environ.get("GITHUB_REF")
     branch = (fallback or "").removeprefix("origin/")
@@ -384,14 +384,18 @@ def shell(cmd, base, here):
 
 
 def open_feeds(todo, top, base, head, here):
-    """{source id: (receiver row, folder)}: the feeds this run takes -- on Actions, not local, both rows in it."""
-    feeds, ids = {}, {r["id"] for r in todo}
+    """{source id: (receiver row, folder)}: the feeds this run takes -- on Actions, not local, both rows in it. On the first
+    commit a feed any command of which holds {base} is not taken: each row is then judged, or not, by its own command."""
+    feeds, ids = {}, {r["id"]: r["command"] for r in todo}
     if not on_actions() or here:
         return feeds
     for r in todo:
         f = r.get("feed")
         if not f or f["row"] not in ids:
             continue
+        if not base and "{base}" in put(" ".join(f.values()), "", module=ids[f["row"]]) and first_commit(head):
+            print("feed not taken: %s -> %s (the first commit has no base): each row runs its own command" % (f["row"], r["id"]))
+            continue
         share = os.path.join(top, r["id"])
         os.mkdir(share)
         code = shell(fill(put(f["before"], share), base, head), base, here)
@@ -431,9 +435,6 @@ def close_feed(r, code, feeds, cmds, base, head, here):
     if r["id"] not in feeds or cmds[r["id"]] is None:
         return
     receiver, share = feeds[r["id"]]
-    if cmds[r["id"]] == FIRST_COMMIT:  # it made no data: a verdict on the absent file would be a false red
-        cmds[receiver["id"]] = "echo not judged: its source %s was not judged" % r["id"]
-        return
     started = time.monotonic()
     done = shell(fill(put(receiver["feed"]["after"], share), base, head), base, here)
     print("feed %s -> %s: after exit %d  %.1f s" % (r["id"], receiver["id"], done, time.monotonic() - started))
diff --git a/forge/tools/ratchets.py b/forge/tools/ratchets.py
index 225d1ed9d..bd8d24d6a 100644
--- a/forge/tools/ratchets.py
+++ b/forge/tools/ratchets.py
@@ -464,7 +464,7 @@ def judge_list(sites, rows, key, files_read, scope_files, out=print, mended=Fals
     """sites: [(identity, detail)], rows keyed by key(row). Returns (sites no row allows, stale keys, keys of rows without a
     reason). A dead scanner (no site while rows exist; no file read while the scope holds files) is judged before stale.
     mended: a recorded --update says that every fault is gone, so no site is no dead scanner; no file read still is one.
-    door: what the caller offers for that case."""
+    door: what the caller offers for that case. The list tools take both from emptying."""
     if rows and not sites and not mended:
         raise Refuse("scanner found nothing (%d rows)%s" % (len(rows), door))
     if scope_files and not files_read:
@@ -479,6 +479,17 @@ def judge_list(sites, rows, key, files_read, scope_files, out=print, mended=Fals
     return [s for s in sites if s[0] not in keys], stale, bare
 
 
+def emptying(spec, root, read, recorded):
+    """(whether a list with no site left may be emptied, the door of the refusal when it may not). A folder of the key code that
+    is not there, or a scope with no file, is a scanner that looked elsewhere: no record empties the list on its word."""
+    lost = [r for r in spec.roots if not os.path.exists(os.path.join(root, r))]
+    if lost or not read:
+        return False, ("; %s; door: name the folder that moved in the key code, or, when its files are gone for good, "
+                       "delete the rows by hand" % ("not there: " + ", ".join(lost) if lost else "no file read"))
+    return recorded, "; door: with every fault mended, --update --record <%s> and a `ratchet-raise: %s clear -- <id>` line" % (
+        shapes(RECORD), os.path.basename(spec.rel))
+
+
 def cleared(old_rows, new_rows):
     """N13's `clear` key: rows at the base, none at HEAD. An empty list switches off judge_list's first dead-scanner branch
     (N16), so emptying is a raise however it was done (t-1992 N4: by hand it passed unseen)."""
@@ -605,9 +616,8 @@ def conclude(mod, a, held, scan):
     for identity, detail in scan.red:
         print(finding(identity, detail))
     live = [r for r in data[spec.field] if spec.key(r) not in scan.skip]
-    door = "; door: with every fault mended, --update --record <%s> and a `ratchet-raise: %s clear -- <id>` line" % (
-        shapes(RECORD), os.path.basename(spec.rel))
-    new, stale, bare = judge_list(scan.sites, live, spec.key, scan.read, scan.files, stale_out(scan.notes), a.update and a.record, door)
+    new, stale, bare = judge_list(scan.sites, live, spec.key, scan.read, scan.files, stale_out(scan.notes),
+                                  *emptying(spec, a.root, scan.read, a.update and a.record))
     for identity, detail in new:
         print(finding(label(identity), detail))
     for line in scan.green:
diff --git a/forge/tools/refs.py b/forge/tools/refs.py
index 783f7d64b..7a41f5903 100644
--- a/forge/tools/refs.py
+++ b/forge/tools/refs.py
@@ -386,7 +386,8 @@ def path_findings(judge, rel, text):
 def named_judge(name, sites, rows, scanned, msgs):
     """N4: a dead scanner names which list it judged (`allow` or `legacy`)."""
     try:
-        return ratchets.judge_list(sites, rows, allow_key, scanned, scanned, msgs.append)
+        return ratchets.judge_list(sites, rows, allow_key, scanned, scanned, msgs.append,
+                                   door="; door: with every fault mended, delete the rows by hand" if scanned else "")
     except Cannot as e:
         raise Cannot("%s list: %s" % (name, e))
 
diff --git a/forge/tools/suppress_ratchet.py b/forge/tools/suppress_ratchet.py
index 84da47e7b..77e42f246 100644
--- a/forge/tools/suppress_ratchet.py
+++ b/forge/tools/suppress_ratchet.py
@@ -96,6 +96,8 @@ def update_with_record(mod, argv):
     if result.broken:
         print("refused: --update while a file cannot be parsed")
         return 1
+    ratchets.judge_list(result.sites, rows, mod.SPEC.key, result.read, result.files, str,  # a dead scanner empties no list
+                        *ratchets.emptying(mod.SPEC, args.root, result.read, True))
     if any(of_product(mod, identity) for identity, _ in result.sites):
         err = ratchets.resolve(args.root, args.record, ("word",))
         if err:
```

## Spot-checks

- "The whole pushed history, root included": three commits, a value shaped like an access key in the root, removed in the tip. Old: `ok secrets`. New: `secret: <sha> a.txt:1 row aws-key-id`, `FAIL secrets (exit 1)`, while `worklist` and `landing` stay `ok` on the real base.
- "A raise door names only its kinds": every caller of `judge_raises` read. `size_ratchet.py` and `rule_cuts.py` take `word`, the list tools take both; the printed ids match.
- No second reader of the message texts changed: grep of `stale .* removed`, `would empty`, `ci-pr-` over the tracked files outside archives and specs; the control `ratchet-raise` gave hits in the same search.

## Trail

Read whole: the diff, `ci.py`, `suppress_ratchet.py`, `vulture_ratchet.py`, `ties.py`, both workflows and job lists, the other vendor's review, ROLES.md, siblings.md. In part: `ratchets.py` (raises, lists, driver), the scans of the other list tools, `refs.py`, `size_ratchet.py`, `rule_cuts.py`, `forge_build.py::ci_rows`.

Runs, all in `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11422ZSB-1`. The workflow's own `run` blocks were taken from the YAML and run by bash in a fresh clone of a local bare repository with the runner's variables set by hand. No hosted run was made or read.

```
control, test_ratchets.py, FORGE_BASE=0...01 and without: 260 passed, 1 skipped, both
probe 1  ci.py fill: the wide range dropped            outcome: killed (3 failed, 6 passed)
probe 2  ci.py whole_history: last line returns True   outcome: killed (2 failed, 7 passed)
probe 3  ratchets.py judge_list: `mended` ignored      outcome: killed (1 failed, 11 passed)

reviewed commit
first push main     base=c1 whole='1' job=1  FAIL secrets (exit 1) ; ok worklist ; ok landing
push, before empty  base=c1 whole=''  job=0  ok secrets
w/x is the default  base=c1 whole=''  job=0  ok secrets
forced push         base=c1 whole=''  job=0  ok secrets
lint, folder moved, --update --record: exit 0 | updated: 2 stale rows removed, rows 0; next run: exit 0
feed, run holds {base}, root: not judged: its source a was not judged ; ok   b

with the patch
push, before empty  base=c1 whole='1' job=1  FAIL secrets (exit 1)
hand start          base=c1 whole=''  job=0  ok secrets
lint, folder moved, --update --record: exit 2 | scanner found nothing (2 rows); not there: app; door: ...
lint, mended, --update --record: exit 0 | rows 0; after the commit with the clear line: exit 0
feed, run holds {base}, root: feed not taken: a -> b (the first commit has no base) ; both rows ran their own command
test_ratchets, test_refs, test_ties, test_universality, test_quality_ratchets, test_code_key, test_home, FORGE_BASE=0...01:
  545 passed, 2 skipped, 15 errors (the known foreign_cwd fixture errors of test_home.py)
test_refs.py again after the last edit of refs.py: 94 passed
rule_cuts, size, lint, clone, suppress, ties, universality, refs against 0ab61d07b: no red line
git apply --check against 0ab61d07b: applies; no CR in the patch
```
