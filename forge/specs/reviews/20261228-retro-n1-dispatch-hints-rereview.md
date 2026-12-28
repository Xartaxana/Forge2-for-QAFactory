# Re-review of retro sweep N1, dispatch hints (t-11277CWD) -- critic t-11294CWD

Reviewed: `git diff 46b8dd481 6ca3e445d` on branch `w/t-11277CWD`; the verdict under it is t-11287CWD. K1 to K9 are its findings, N1 to N7 are new here.
K1 to K9 are closed. No finding blocks the merge; N1 to N7 are fixed in this round, before the merge. The patch that fixes them stands at the end; it ran in a scratch clone.

## Verdict per item
The commit was compared line by line with the patch of the first verdict: all of the patch is in, the only differences are F18, F22, TESTING.md, CLOUD.md and `SystemExit` in `on_cloud`.

- K1 (a tool with a role word): fit -- closed: `pytest test_dispatch_line.py -k role_word` 4 passed; probe 1 killed on the web-fetch row
- K2 (a broken session_start.py): fit_with_fixes -- closed: `new` with NameError, sys.exit(3), SyntaxError and no file at `SESSION_START` gives exit 0 and "whether this is a cloud host is not judged" four times; no row holds it (N6), and another hook still kills `new` (N1)
- K3 (narrow Go test): fit_with_fixes -- closed: `go test -run 'A|B' ./cmd/...` and an owned `_test.go` or testdata give no line, `./tools/x` alone gives it (`-k go_test`); a quoted target is now lost (N3)
- K4 (builder's clause): fit -- closed: read against builder.md; it names outside input and the budget's exit
- K5 (critic's clause): fit -- closed: the clause names only the AWS secret key variable, which `factory/data/secret-patterns.yaml` refuses
- K6 (requirement lines): fit -- closed: `new --help` prints the lines with "not judged by `new`"
- K7 (`--role` twice): fit -- closed: `--role scout --role critic` gives exit 2, "--role given twice"; probe 2 killed
- K8 (newline in `--changes`): fit_with_fixes -- closed: exit 2, "--changes holds a newline"; no row (N6)
- K9 (`plan 40,000`): fit -- closed: `PLAN_KEY` finds no key in `40,000`, `40,000,000` and `1234`, and still finds `3.1` in `3.1,3.2`, `3` in `3, then`, and `12a`; `test_refs.py -k plan-digits` passed
- both Windows test fixes: fit -- `-k absent_at_both` and `-k stored` passed in the worktree
- F18 (`-count=1`): fit_with_fixes -- the clause is true but misses 50 of 521 builder dispatches with a `go test` (N5); the TESTING.md line names a wrong cause (N4). Its place, beside the local run in item 7, is right
- F22 (stop, hold, state): fit -- in the requirements print, marked as not judged; it asks what lifts the state, who does it and what goes on
- CLOUD.md: fit_with_fixes -- `new` with `CLAUDE_CODE_REMOTE=true`: owns `x.py` gives the PATH words and no `GOTOOLCHAIN`, owns `factory/tools/p/x.go` gives both, so both insertions are true for a dispatch with no Go owns; the first is not true for an environment at another path (N7)

## Findings
None blocks. All are fixed before the merge.

**N1. forge/tools/dispatch.py L680 (`foreign_write`), reached from L1121, L1129 and L1131 of `prepared`.** This answers `siblings`: `hook()` has three callers, and this one has no guard. A foreign_write.py that does not load (NameError, SyntaxError, no file) ends `new` in a traceback for any dispatch with a DoD, because every DoD is put in backticks and `envs` reads it. It is K2's failure through another door. It also defeats the guard of `caps_line`: foreign_write.py imports budget.py, so `raise NameError('x')` in budget.py itself still kills `new` (run in the clone). `main` has the same code, so the branch did not bring it; the file is in this node's owns. Fix: one line says what is not judged, the rest prints.

**N2. forge/tools/dispatch.py L166 (`caps_line`) and forge/hooks/dispatch_line.py L109 (`plan`).** The same class, in this round: yes. `sys.exit(3)` in budget.py ends `new` with 3; `sys.exit(0)` at import of dispatch.py ends the hook with exit 0 and not one word, so the journal line is lost silently, against "Every no-line case is said" in the hook's own docstring. With NameError the same hook says it. No module has such an exit today, so the risk is small; but the commit closed it in one of three twins that name each other in comments. Fix: the same tuple in both.

**N3. forge/tools/dispatch.py L955 (`go_test_lines`), from the first verdict's own patch.** `QUOTED.sub("")` deletes a quoted target too: for `go test "./cmd/factory" ./tools/x` and `go test './...'` the line says that the command's tests "stand in no named target", which is false; `go -C "factory" test ./tools/x` loses a line that is due. Over the 663 dispatches of the journal with a `go test` (121 with quotes) no result changes, so no real case yet. Fix: inside quotes only the separators are replaced.

**N4. forge/TESTING.md L32.** "the go command hashes every file a test opened" is not what it does: `hashOpen` in `cmd/go/internal/test/test.go` takes size and time and says "do not attempt to hash the entirety of their content". `go_checks.py` L28 already says it rightly: it "stats them all afterwards". Also "this Windows machine" is read on cloud hosts too. Fix: the sentence in the patch. The same wrong word stands in section 5 of `forge/specs/20261228-text-and-complexity-commands-spec.md`, for the Lead.

**N5. forge/tools/dispatch.py L95 (`GO_CLAUSE`).** The order hangs on owned Go files, but it is about running tests. Of 521 builder dispatches in the journal whose DoD holds a `go test`, 50 own no Go (example: t-11181TSQ, craft texts), and those builders are not told. Fix: a clause of its own, given for owned Go or a `go test` in the DoD or `--test`. The wording "run every go test with go test -count=1" is made plain.

**N6. forge/tests/test_dispatch_paths.py: rows owed for K2 and K8, none for K7.**
- K7 has its row: `test_unjoined_flags_once_and_one_line` walks `ONCE`, which now holds `role`; probe 2 is killed there.
- K2: owed. It is the safe answer on an unknown at a door, and it was a blocker; probe 3 (`return False` again) survived. The new table covers the three hooks at once (N1, N2).
- K8: owed, and it costs one word in the list of an existing row.
The commit names no row as not written.

**N7. forge/CLOUD.md L16.** `new` always prints `$HOME/.forge-venv312`; `cloud_start.sh` takes another path from `FORGE_CLOUD_VENV` and prints its own prefix. "(`dispatch.py new` prints it on a cloud host)" is then not true. Fix: "for the default environment".

## Standing questions
- Q1 fit to the spec: fit_with_fixes -- F18 (N4, N5)
- Q2 silent points: fit -- `SystemExit` in `on_cloud`, beyond the patch, goes the safe way: said, not dropped
- Q3 seams: fit -- additions are local. `git merge-tree` with `origin/main` shows no conflict
- Q4 class completeness: fit_with_fixes -- N1, N2
- Q5 tests: fit_with_fixes -- N6. The changed rows trace to K1, K3 and K9. Branch: 88 test lines added against 128 code lines; the patch adds about 14 and 25. No duplicate row, no row to cut
- Q6 DUPLICATION AND CONSISTENCY: fit_with_fixes -- N4, one cause told in two ways (`go_checks.py` L28 and TESTING.md L32)
- Q7 CODE QUALITY: fit -- none found: the changed functions stay short; `prepared` has complexity 20 (limit 20) and stays at 20 with the patch
- Q8 hygiene: fit -- LF kept, 0 of 66 added lines hold Cyrillic
- Q9 ratchets: fit -- no baseline or budget row in the diff
- Q10 architecture: fit -- the commit names AR-27 and AR-28, as asked. VARIETY: fit_with_fixes -- an unknown state of foreign_write.py stops `new` (N1)
- Q11 judgment in code: fit -- clauses and facts only
- Q12 one road: fit -- no project or language name reaches a shared mechanism in this diff. Factory node: n/a, forge tools only
- otherwise: fit_with_fixes -- tried: a role word with no header (silent, as a tool); a header with no id in the description (told); a hook broken in four ways (N1, N2); a quoted target (N3); a builder with no Go owns who runs Go (N5); an environment at another path (N7)

class completeness: axes walked: load failure by kind (NameError, sys.exit, SyntaxError, no file) by each `hook()` caller (session_start, budget, foreign_write) and the twin in dispatch_line.py; quote forms of a Go target; number forms after the plan word; Go ordered by owns and by DoD. Neighbour left as it is: `runs_new`, read by budget.py under its own guard.

replacement texts: N1 to N7 re-read; not re-read: none. Traced or run: each hook broken in four ways and sound; nine Go target forms; a builder with Go owns, with none and a `go test`, and with neither; the hook with sys.exit(0) in dispatch.py.

## Trail
- probe 1: dispatch_line.py, `and HEADER.search(prompt)` dropped, `test_role_word_makes_a_worker` -- `outcome: killed` (1 failed, 3 passed)
- probe 2: dispatch.py, `action=Once` of `--role` dropped, `test_unjoined_flags_once_and_one_line` -- `outcome: killed` (2 failed, 2 passed)
- probe 3: dispatch.py, `on_cloud` answers False on a failed load, `test_duties_per_role_go_and_cloud` -- `outcome: survived` (6 passed); no test holds the text of `CLOUD_UNKNOWN` (N6)
- all by `mutate_once.py --root` on the worktree; control before them 4 and 10 passed; `git status --porcelain` empty before and after
- the patch, in the clone: 24 passed (test_dispatch_paths, touched tables), 6 (`-k go_test`), 8 (test_dispatch_line, `role_word or stored`), 2 (test_token_tools, `caps_hook or env_prefix or ci_run`); `ci.py --only suppress,lint,universality` ok
- new rows against older code: on 6ca3e445d 4 red (budget with sys.exit, foreign_write three ways); on 46b8dd481 8 red, K2 and K8 among them
- the CLOUD.md line of the patch was added after those runs; no test reads it
- not run: whole test files, by the order of the dispatch; the builder's 412 and 73 passed were not repeated
- CI: `gh pr list --head w/t-11277CWD` shows no pull request, so no CI run was read
- read: the fix diff, the first verdict, spec section 5, the decision rows, dispatch.py L85 to L170 and L570 to L1218, dispatch_line.py, `_io.py::guard`, cloud_start.sh head, TESTING.md, go_checks.py head

## Fixes, against 6ca3e445d
`git diff -U0`; `git apply --unidiff-zero` takes it.

```diff
--- a/forge/CLOUD.md
+++ b/forge/CLOUD.md
@@ -16 +16 @@ Read by the Lead or the Architect of a cloud session after `forge/BOOT.md`, when
-- Put that prefix before every python, `git commit` and `git push` command (the git hooks run the `python` first on PATH), and into every worker's dispatch (`dispatch.py new` prints it on a cloud host): a shell call keeps no state, and an export written to the profile does not reach the next call (measured).
+- Put that prefix before every python, `git commit` and `git push` command (the git hooks run the `python` first on PATH), and into every worker's dispatch (`dispatch.py new` prints it on a cloud host, for the default environment): a shell call keeps no state, and an export written to the profile does not reach the next call (measured).
--- a/forge/TESTING.md
+++ b/forge/TESTING.md
@@ -32 +32 @@ Card C1-6 (amended by B8). Rule text for workers; each rule is stated once.
-   A local `go test` takes `-count=1`: without it the go command hashes every file a test opened for its result cache; on this Windows machine two runs of the factory's `free` package passed 30 minutes, with it they took 180 to 270 seconds (local Lead, 28.12.2026).
+   A local `go test` takes `-count=1`: without it the go command stats every file a test opened, for the key of its result cache; on the owner's Windows machine two runs of the factory's `free` package passed 30 minutes, with it they took 180 to 270 seconds (local Lead, 28.12.2026).
--- a/forge/hooks/dispatch_line.py
+++ b/forge/hooks/dispatch_line.py
@@ -109 +109 @@ def plan(payload):
-    except Exception as exc:  # as dispatch.py::caps_line does for budget.py
+    except (Exception, SystemExit) as exc:  # as dispatch.py::caps_line does for budget.py
--- a/forge/tests/test_dispatch_checks.py
+++ b/forge/tests/test_dispatch_checks.py
@@ -84 +84 @@ FACTS = [  # (role, owns, extra args, [(fragment, count)], expected from, catalo
-FACTS += [pytest.param("builder", (own,), ["--dod", "`%s`" % dod], [("run the changed packages too", n)], "retro bd3b7f8f", None, 0, id="go_test-%d" % i)
+FACTS += [pytest.param("builder", (own,), ["--dod", "`%s`" % dod], [("run the changed packages too", n), ("go test always with -count=1", 1)], "retro bd3b7f8f", None, 0, id="go_test-%d" % i)
@@ -86 +86 @@ FACTS += [pytest.param("builder", (own,), ["--dod", "`%s`" % dod], [("run the ch
-                                             ("factory/tools/a.go (new)", "go test ./...", 0), ("factory/tools/a.go (new)", "go test -run 'A|B' ./cmd/...", 0), ("factory/tools/a_test.go (new)", "go test ./tools/x", 0), ("factory/own.go", "go test ./tools/x", 0)])]
+                                             ("factory/tools/a.go (new)", "go test ./...", 0), ("factory/tools/a.go (new)", "go test -run 'A|B' './cmd/...'", 0), ("factory/tools/a_test.go (new)", "go test ./tools/x", 0), ("factory/own.md (new)", "go test ./tools/x", 0)])]
--- a/forge/tests/test_dispatch_paths.py
+++ b/forge/tests/test_dispatch_paths.py
@@ -485,0 +486,10 @@ def test_cloud_toolchain_words(tmp_path, capsys, monkeypatch, path, mod, want):
+@pytest.mark.parametrize("src", ["raise NameError('x')\n", "import sys\nsys.exit(3)\n", None])
+@pytest.mark.parametrize("name,said", [  # expected from: AR-27; reviews t-11287CWD K2, t-11294CWD N1, N2: a hook that does not load is said, `new` goes on
+    ("SESSION_START", "whether this is a cloud host is not judged"), ("BUDGET", "caps: missing"), ("FOREIGN", "DoD commands not judged")])
+def test_a_hook_that_does_not_load_is_said(tmp_path, capsys, monkeypatch, name, said, src):
+    seeded(tmp_path)
+    src and put(tmp_path, "hook.py", src.encode())
+    monkeypatch.setattr(dispatch, name, str(tmp_path / "hook.py"))
+    assert dispatch.main(["--root", str(tmp_path)] + BASE + ["--owns", "factory/x.go (new)"]) == 0 and said in capsys.readouterr().out
+
+
@@ -490 +500 @@ def test_unjoined_flags_once_and_one_line(tmp_path, capsys, values, code, said):
-    for f in dispatch.ONCE if len(values) > 1 else ["carry-skip"]:
+    for f in dispatch.ONCE if len(values) > 1 else ["carry-skip", "changes"]:
@@ -495 +505 @@ def test_unjoined_flags_once_and_one_line(tmp_path, capsys, values, code, said):
-            got = dispatch.main(["--root", str(tmp_path)] + base + [w for v in values for w in ("--" + f, v)] + ["--owns", "x (new)"])
+            got = dispatch.main(["--root", str(tmp_path)] + base + [w for v in values for w in ("--" + f, v)] + ["--owns", f + " (new)"])
--- a/forge/tools/dispatch.py
+++ b/forge/tools/dispatch.py
@@ -95 +95,3 @@ GO_CLAUSE = ("; run python -B forge/tools/go_checks.py cyclomatic after your las
-             "functions on CI only); run every go test with go test -count=1")
+             "functions on CI only)")
+# retro sweep F18: hung on the run, not on the owns: 50 of 521 builder DoDs with a go test own no Go
+GO_COUNT = "; run go test always with -count=1 (forge/TESTING.md)"
@@ -166 +168 @@ def caps_line(root, role):
-    except Exception:  # noqa: BLE001 -- the header is printed either way, the cause named
+    except (Exception, SystemExit):  # noqa: BLE001 -- the header is printed either way, the cause named
@@ -581 +583 @@ def on_cloud():
-    except (Exception, SystemExit):  # as caps_line, plus a sys.exit at import: the header is printed either way
+    except (Exception, SystemExit):  # as caps_line: the header is printed either way
@@ -605,0 +608 @@ def duties(a, owns, rels):
+            + (GO_COUNT if a.role == "builder" and (any(go_owns(q) for q in rels or owns) or GO_TEST.search("%s %s" % (a.dod, a.test))) else "")
@@ -682,0 +686,14 @@ def foreign_write():
+def shell_unread():
+    """[] when foreign_write.py, the shell reader of the DoD, loads; else the one line that says what is not judged (caps_line's rule)."""
+    try:
+        foreign_write()
+    except (Exception, SystemExit) as exc:  # as caps_line: the header is printed either way
+        return ["DoD commands not judged (ci jobs, environment prefix): forge/hooks/foreign_write.py not loadable: %r" % exc]
+    return []
+
+
+def with_shell(otherwise, read, *args):
+    """read(*args), or `otherwise` when the shell reader does not load (shell_unread says it once)."""
+    return otherwise if shell_unread() else read(*args)
+
+
@@ -749 +766 @@ GO_TEST = re.compile(r"\bgo(?:\s+-C\s+\S+)?\s+test\b([^;&|`]*)")
-QUOTED = re.compile(r"'[^']*'|\"[^\"]*\"")  # a -run pattern may hold `|`, which ends no command inside quotes
+QUOTED = re.compile(r"'[^']*'|\"[^\"]*\"")  # a `|` of a -run pattern ends no command inside quotes; a quoted target stays a target
@@ -955 +972 @@ def go_test_lines(a, dod, rels):  # retro bd3b7f8f: two tests of ./cmd/factory f
-    runs = GO_TEST.findall(QUOTED.sub("", " ".join(TICKS.findall(dod or ""))))
+    runs = GO_TEST.findall(QUOTED.sub(lambda m: re.sub(r"[;&|`]", " ", m[0]), " ".join(TICKS.findall(dod or ""))))
@@ -997 +1014 @@ def fact_lines(a, dod, rels, bases):
-    return (memory_lines(a) + changes_lines(a, rels, bases) + none_named(a, rels) + battery_lines(a) + unknowns_lines(a) + ci_only_lines(a, dod, rels)
+    return (memory_lines(a) + changes_lines(a, rels, bases) + none_named(a, rels) + battery_lines(a) + unknowns_lines(a) + with_shell([], ci_only_lines, a, dod, rels)
@@ -1121 +1138 @@ def prepared(a, loaded, carry, bases, ctx):
-    dod = with_ci_run(a, dod)
+    dod = with_shell(dod, with_ci_run, a, dod)
@@ -1129 +1146 @@ def prepared(a, loaded, carry, bases, ctx):
-            for line in list(ctx) + retry_lines(a.root, loaded[0], task) + ci_lines(a.root, dod, a.owns) + fact_lines(a, dod, rels, bases):
+            for line in list(ctx) + retry_lines(a.root, loaded[0], task) + shell_unread() + with_shell([], ci_lines, a.root, dod, a.owns) + fact_lines(a, dod, rels, bases):
@@ -1131 +1148 @@ def prepared(a, loaded, carry, bases, ctx):
-            for line in envs(dod):
+            for line in with_shell([], envs, dod):
```

fit_with_fixes
