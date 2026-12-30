# Review t-11490ZSB: the budget hook of session accounting

Branch `w/t-11481ZSB` at 2fe2edda1 against origin/main 372afb6c8. The count and the journal's fields are t-11489ZSB's.

- N4 marks: fit_with_fixes -- F4
- N4 cloud line: fit_with_fixes -- F3, F5
- N5 one-call line: fit_with_fixes -- F1, F2
- N6 first step of a brief: fit -- one line, after the stored header
- N7 `forge/docs/session.md`: fit -- the sentence says what the code does
- Overall: fit_with_fixes -- five fixes before the merge in one patch, none a blocker

## Findings

**F1. A long shell command in the transcript holds the hook, and the cap with it.** `forge/hooks/budget.py::reads` (188-204). Fix before merge. The shell reader's time grows with the square of the length. Input: a worker at 400000 of 400000 tokens, its last line a Bash call `cat ` and 40,000 backslashes. origin/main: exit 2, `budget cut`. Branch: no answer in 45 s. The state is saved after the scan, so every later call reads the same line again. A hook the harness stops refuses nothing (documented behaviour, not measured here). Surface: length. Neighbours, 200,000 characters: one quoted word 0.9 s, comment lines 4.7 s, `${ #` 40 s, a heredoc 0.04 s. Rare: the longest of 37,563 real shell commands here has 19,044 characters. Fix: over 4000 characters the call is not read as a read (2% of real calls), which errs to silence. With it: exit 2 in 0.8 s.

**F2. A call after a new Bash line is about 50 ms slower where Python writes no bytecode.** `budget.py::reads` (197), `forge/hooks/foreign_write.py` (94). Fix before merge. Cause: the late `import foreign_write` costs 178 ms uncached in isolation, on a busy machine; 134 of it is `secret_scan` (argparse, tempfile), which this reading never uses, and 25 a second compile of `budget.py` itself, since the running copy is named `__main__`. The live hooks appear to run uncached: `usage_line` is imported at every call and has no file in the main checkout's `__pycache__`. Fix: `secret_scan` is imported inside the three functions that use it, and the running module serves as `budget`. `foreign_write`, which runs on each shell call, loses the same import. This widens owns by `forge/hooks/foreign_write.py`: the Lead's word.

**F3. The cloud line accuses a right start when both roles are bound to one model in two spellings.** `budget.py::astray` (641). Fix before merge. Input: architect.md `fable`, settings.json `fable[1m]` or the full id, brief `role: lead`. Output: the line is printed. The spec says such a project is never told. Fix: the two names are compared with the model that runs.

**F4. No row guards the `try` of `asides`.** `forge/tests/test_hooks.py::test_budget_cut_stands_without_the_shell_reader`. Fix before merge. A mutant that lets the exception out survived that row, and no other test names the fault. Then a fault in a mark lets a worker past its cap. Fix: the same row also breaks the marks.

**F5. Two sentences claim more than the code.** Fix before merge. `reads`: "Anything unsure is False", but a command in backticks, `sort -o`, `git diff --output`, `sed -n --in-place=.b`, sed's `w` and `uniq a b` read as reads. As advice this is harmless; the docstring now names them. `forge/CLOUD.md`, Before the start: the detector sees the Architect's model alone, not any wrong model.

## Edge 7: time

One copied transcript of 22 MB, trees in alternating or random order, ms, medians. "Uncached" is `PYTHONDONTWRITEBYTECODE=1`, as in this machine's shells.

| run | old | branch | with the patch |
|---|---|---|---|
| no new line, uncached, 20 | 214 | 208 | - |
| no new line, uncached, 40 | 355 | 357 | 343 |
| new Bash line, uncached, 20 | 231 | 325 | - |
| the same, 20 | 234 | 240 | 255 |
| the same, 40 | 403 | 453 | 392 |
| the same, 20 | 272 | 320 | 272 |
| new Bash line, cached, 40 | 258 | 296 | 254 |
| the same, 20 | 148 | 165 | 156 |

The paired difference of the last two uncached runs is +47 and +45 for the branch, +6 and +10 with the patch. Processor cycles, which other load moves less: +17% and +19%, with the patch +3% and +1%. So: no new line, no change; a new Bash line, at the 50 ms limit uncached, below it cached. The +112 was mostly drift, but not all. The first full read of a 230 MB transcript: 1.2 s old, 1.8 s branch, 2.3 s patched, three reads each on a noisy machine; once a state.

## Seam and class notes

- Q1 spec: fit but F1 (edge "no fault skips a cap") and F3.
- Q2 silent points: fit; an empty or absent binding is silent, a damaged old state still cuts.
- Q3 seams: fit; additive, `session_start.py` one word.
- Q4 class completeness: length, quoting, comments, heredocs, null bytes, another shell and wrong types walked for `reads`; bindings walked for `astray`; siblings of axis 1: budget, session_start, dispatch, docs.
- Q5 tests: fit_with_fixes, F4; expected values come from the spec; no duplicate row; the file adds 106 test lines against 179 changed in `budget.py`.
- Q6 DUPLICATION AND CONSISTENCY: none found: `cloud_text`, `read_dispatch`, `foreign_write.events/parse/git_target` are reused; `reads_too` holds four git words where `foreign_write.GIT_READ` holds more, as the decision lists.
- Q7 CODE QUALITY: none found: read every new function; the longest is 15 lines, nesting 2.
- Q8 line ends: fit, no CR added.
- Q9 ratchets: no baseline raised in the reviewed files; two allow rows in `forge/project/refs.json`, `drill.py` and `window.py`, reason "a byte copy".
- Q10 architecture: the hook's own rule, no call past a cap, breaks only by F1. VARIETY: an unknown model, host or key prints nothing and blocks nothing.
- Q11 judgment in code: fit; both lines are advice.
- Q12 one road: fit. Nothing here is in `factory/`: its lines, `otherwise:` included, are n/a.
- What can go: nothing more in N4. N5 comes out whole by its commit and `read_chain`, as the spec plans.

## Spot-checks

- Marks on a cloud host: several steps at once give one `session_spend`; the next call none; a new model one more; two parallel calls write each mark twice, as the spec allows; a local host none; `journal_tokens` false: the model mark alone.
- A worker over its cap with two marks owed: exit 2, `cut` journaled first. The marks are written before the exit, so a busy journal delays that refusal; the cut is saved by then and holds at the next call.
- Old state: read again once, spend not doubled at the second call, `t0`, `said` and the cut kept.
- `spend_step` and `read_chain` of 0, -5, true, "1", 1.5, null, [1]: silent, no error. Caps absent or malformed: `caps missing`. No main row: the worker is still cut.
- Cloud line: right model, `role: architect`, no role line, `> role: lead`, a role line in backticks, no binding file: silent. Residual: an Architect's brief with no role line of its own that quotes `role: lead` at a line's start is told; `CLOUD.md` asks each brief for the line.
- Streak: pipes count; a redirect to a file, a write in a chain and two reads in one message break it; a second streak prints again. A denied call counts (by reading: the hook sees no verdict).
- Codex on a cloud host: one `session_spend`, no model, no one-call count.
- The builder's failing row `test_handoff_drive_case_and_relative[rep.md-REP.md-False-False]` fails on origin/main too: confirmed.
- `similar:` and `friction:` match the diff.

replacement texts: F1-F5 re-read; not re-read: none. Traced or run: a short read, a write, a long command, a list as command, PowerShell; the lead bound to another model, the same alias, a suffix, a full id, none.

## Probe

`mutate_once.py` in a scratch clone of 2fe2edda1, since another critic reads the worktree; control 19 passed.

1. `asides`: `except Exception` to `except ZeroDivisionError`: survived (F4).
2. `close_reply`: the mark `chain` kept: killed.
3. `spend_mark`: `<=` to `<`: killed.

The row F4 adds was run green, not against its mutant: the limit of three was used.

## Trail

- Read: the spec; both reports; `budget.py`, `_io.py`, `usage_line.py` (1-80); `foreign_write.py` (84-96, 119-530, 680-775); the diff of the named paths; `caps.json`; the hook rows of `settings.json`.
- Run on the patched clone: `test_hooks.py -k "budget or hung or form or foreign or main_rule or session"` 223 passed; `test_irreversible.py` 24 passed; both before F4's row and the `CLOUD.md` words. After F4's row: `-k "astray or budget_reads or cut_stands or main_checkout or handoff_drive"` 40 passed, 1 failed, the row above.
- Run on the branch's clone: `test_token_tools.py -k "journal_tokens_key or header or new"` 23 passed.
- Not run: the ratchets on the patch, `size` among them; the branch has no pull request, the builder's report gives `ci.py --local` exit 0.
- Scratch scripts for time and edges: deleted with the copied transcript.

## Patch (F1-F5)

`git apply` on 2fe2edda1.

```diff
diff --git a/forge/CLOUD.md b/forge/CLOUD.md
index c8fcc4fef..4fd62594e 100644
--- a/forge/CLOUD.md
+++ b/forge/CLOUD.md
@@ -5,3 +5,3 @@ Read by the Lead or the Architect of a cloud session after `forge/BOOT.md`, when
 ## Before the start
-- For Lead-class work name the Lead's model in the start call. When the call answers that the model was ignored, tell the owner at once, in one line: start the card with the Lead's model picked. Whoever made the call reads the model from the session's first events before the track goes on; when that session has ended, the cloud session's own first message says it (Role and acceptance). (detector: `budget.py` says it at the session's first tool calls when the brief holds `role: lead`) (case: the decision lists of three pull requests each say their cloud session, started for a Lead's track, ran on the Architect's model)
+- For Lead-class work name the Lead's model in the start call. When the call answers that the model was ignored, tell the owner at once, in one line: start the card with the Lead's model picked. Whoever made the call reads the model from the session's first events before the track goes on; when that session has ended, the cloud session's own first message says it (Role and acceptance). (detector: `budget.py` says it at the session's first tool calls when the brief holds `role: lead` and the model is the Architect's; no other wrong model) (case: the decision lists of three pull requests each say their cloud session, started for a Lead's track, ran on the Architect's model)
 - A cloud session sees only the work list that stood on `origin/main` before its clone. So before the start call or the card, in the main checkout, the starter: (1) takes every record of the brief, `python -B forge/tools/worklist.py set <id> --state in_work --note "cloud: <name of the session or card>"`; a refusal means another session holds the record: it leaves the brief; (2) commits the two stores and gets them onto `origin/main` by a landing pull request (`main` takes only a commit whose `all-green` check passed); a session that does not land `main` itself asks the session that does (COORDINATOR, Parallel writers). It makes no start call and no card before the take stands on `origin/main`; while the landing waits or is red, it does other work; (3) writes that name, the record ids and a line `role: lead` or `role: architect` into the brief, or `records: none` with the role line. After the landing nobody on the owner's computer changes these records until the cloud branch has landed, and the starter does not free them: a state or a `note_ru` changed on both sides stops the stores' merge. (discipline; detector: the cloud session's check, First command; none for a brief with no name) (case: 27.12.2026: a card proposed at night for two records was started after a local Lead had taken both; the cloud Lead used about [private] tokens and its plan critic [private], by its retro, before the clash was seen; the same day: `state: changed on both sides`)
diff --git a/forge/hooks/budget.py b/forge/hooks/budget.py
index 098fa5186..12b576a95 100644
--- a/forge/hooks/budget.py
+++ b/forge/hooks/budget.py
@@ -116,2 +116,3 @@ ONE_CALL = ("one-call reads: the last %d replies each carried a single read-only
 READ_TOOLS = ("Read", "Grep", "Glob")
+READ_MAX = 4000  # a longer shell command is not read: the shell reader's time grows with the square of the length
 READ_HEADS = tuple("cat cd cut echo export grep head ls printf pwd sort tail tr uniq wc".split())
@@ -189,3 +190,4 @@ def reads(call):
     """True for a tool call that only reads. Anything unsure is False and breaks the streak; so is any fault, the import's too: an
-    error out of here would let a worker past its cap."""
+    error out of here would let a worker past its cap. Residuals, read as reads: a command inside backticks, a write by an option or a
+    second name (`sort -o`, `git diff --output`, `sed --in-place=`, sed's `w`, `uniq a b`)."""
     try:
@@ -196,5 +198,8 @@ def reads(call):
             return False
+        cmd, ps = call["input"]["command"], name == "PowerShell"
+        if len(cmd) > READ_MAX:
+            return False
+        sys.modules.setdefault("budget", sys.modules[__name__])  # foreign_write imports budget: run as a script, no second copy
         import foreign_write as fw  # late: a shell call alone is read by the shell reader
-        ps = name == "PowerShell"
-        segs = [e for e in fw.events(call["input"]["command"], ps) if e[0] == "seg"]
+        segs = [e for e in fw.events(cmd, ps) if e[0] == "seg"]
         cmds = [fw.parse(e[1], "", ps) for e in segs]
@@ -640,3 +645,4 @@ def astray(root, model, path):
         read_dispatch(brief, path)
-        if bound and bound in model and isinstance(lead, str) and lead != bound and brief["role"] == "lead":
+        same = lead.split("[")[0]  # an alias, a full id or one with a suffix may name the same model
+        if bound and bound in model and same not in model and model not in same and brief["role"] == "lead":
             return [ASTRAY % model]
diff --git a/forge/hooks/foreign_write.py b/forge/hooks/foreign_write.py
index d6a1f2942..f48e0a301 100644
--- a/forge/hooks/foreign_write.py
+++ b/forge/hooks/foreign_write.py
@@ -93,3 +93,2 @@ from hio import io as HIO  # noqa: E402
 from budget import SHELLS  # noqa: E402  (the one copy, B17)
-import secret_scan as ss  # noqa: E402  (its git() is the one git runner of the hooks)
 
@@ -683,2 +682,3 @@ def commit_word(tree, word):
     """True when git resolves the word as a commit (checkout then moves the branch)."""
+    import secret_scan as ss  # late: its git() is the one git runner of the hooks, and most calls need none
     try:
@@ -740,2 +740,3 @@ def other_repository(tree, main):
     unknown) is False: the rule keeps judging."""
+    import secret_scan as ss
     try:
@@ -766,2 +767,3 @@ def main_refusal(sub, rest, tree, root=None):
     if letter == "a":
+        import secret_scan as ss
         try:
diff --git a/forge/tests/test_hooks.py b/forge/tests/test_hooks.py
index 4a8c1a44d..795f58dfd 100644
--- a/forge/tests/test_hooks.py
+++ b/forge/tests/test_hooks.py
@@ -2443,3 +2443,4 @@ def test_budget_marks(tmp_path, monkeypatch, cloud, step, spends):
     ("true", "role: architect", "m-arch-1", "m-lead", False), ("true", "go", "m-arch-1", "m-lead", False),
-    ("true", "role: lead", "m-lead-1", "m-lead", False), ("true", "role: lead", "m-arch-1", "arch", False)])
+    ("true", "role: lead", "m-lead-1", "m-lead", False), ("true", "role: lead", "m-arch-1", "arch", False),
+    ("true", "role: lead", "m-arch-1", "arch[1m]", False), ("true", "role: lead", "m-arch-1", "m-arch-1", False)])
 def test_budget_astray_line(tmp_path, monkeypatch, cloud, brief, model, lead, told):
@@ -2498,3 +2499,3 @@ def test_budget_one_call_line(tmp_path, breaker):
             "S=/d; grep x $S/f | cut -c1-80", "grep x f; echo --; cat g", "sed -ne 5p f"]),
-    (False, ["S=1", "export A=1", "echo a > b", "grep x f && rm f", "cat a > b", "sed -i s/a/b/ f", "git push", "python x.py"])])
+    (False, ["S=1", "export A=1", "echo a > b", "grep x f && rm f", "cat a > b", "sed -i s/a/b/ f", "git push", "python x.py", "cat " + "a" * 4000])])
 def test_budget_reads(want, calls):
@@ -2505,3 +2506,3 @@ def test_budget_reads(want, calls):
 
-# expected from: N5 test 1, last row: a fault of the shell reader never lets a worker past its cap
+# expected from: N5 test 1, last row, and N4 (one try around the marks): a fault of the shell reader or of the marks never lets a worker past its cap
 def test_budget_cut_stands_without_the_shell_reader(tmp_path, monkeypatch):
@@ -2511,3 +2512,5 @@ def test_budget_cut_stands_without_the_shell_reader(tmp_path, monkeypatch):
     put(tp[:-6] + "/subagents/agent-a1.jsonl", json.dumps(line) + "\n")
+    import budget
     monkeypatch.setitem(sys.modules, "foreign_write", None)
+    monkeypatch.setattr(budget, "positive", None)  # the marks raise
     assert call_wall(root, tp, monkeypatch)[0] == 2
```
