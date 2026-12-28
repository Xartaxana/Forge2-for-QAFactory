# Review of retro sweep N1, dispatch hints (t-11277CWD) -- critic t-11287CWD

Reviewed: branch `w/t-11277CWD`, head 46b8dd481, against its merge base with `main`. `L<n>` below is a line of the reviewed head.
K1 to K3 block the merge. K4 to K9 are fixed in the same round. The code of every fix stands at the end; it ran in a scratch clone.

## Verdict per item
- F2 (joined values, a repeat): fit_with_fixes -- values and lines join and nothing is lost; `--role` still keeps its last value silently (K7); `--changes` takes a newline the print says it does not (K8)
- F3 (scout started as general-purpose): blocker -- the real scouts now get their line, but a web-fetch that names a task gets one too (K1)
- F5 (plan key): fit_with_fixes -- done as ruled; a count written with a comma is still read as a key (K9)
- F9 (narrow Go test): blocker -- the fact is false when the DoD names `./cmd/...`, and it advises the full set (K3)
- F10 (cloud words): blocker -- a hook file that fails to load for four kinds of cause is handled, any other kills `new` (K2)
- F11 (critic's clause): fit_with_fixes -- "refuses both" is false for every provider but one (K5)
- F12 (clauses per role, requirement lines): fit_with_fixes -- the builder's clause contradicts builder.md (K4); two lines read as conditions `new` checks (K6)

## Findings
**K1. blocks. forge/hooks/dispatch_line.py L91 (`not_a_worker`). failure_class: spec** (row F3 names the description alone). A launch of a tool whose description opens with a role word and names a task is journaled as that task's dispatch. Real case, session a273aa52, 02.12.2026 10:48: type web-fetch, `scout: spot check of t-9210 claim`. Replayed through both hooks on a copy of that journal: main writes nothing; the branch writes `role:scout handle:ab12` on t-9210 and tells the Lead of a repeat dispatch. This is the class L-75 closed. An Explore launch `scout: which accepted commits ...` now also gets the "NOT written" note, and so does `architect: ...`, because `architect.md` is in the hook's role set and not in `dispatch.py::ROLES`.
What separates them, measured over the local transcripts: of 15 launches of a non-role type that open with a role word, the 12 real scouts hold a `task: t-<n>` line in the prompt, the 3 others hold none. Fix: ask for that line too.

**K2. blocks. forge/tools/dispatch.py L571 (`on_cloud`). failure_class: capability.** The docstring says "never a crash". With `raise NameError('x')`, ValueError or RuntimeError in session_start.py, `new` ends in a traceback on every host, so no dispatch can be prepared while that hook is broken. With a SyntaxError or no file the clause is dropped with no word, on a cloud host too: an unknown read as "not cloud". `caps_line` in the same file catches everything and names the file. Fix: the same here.

**K3. blocks. forge/tools/dispatch.py L742 to L744 and L943 (`go_test_lines`). failure_class: capability.** Replayed over the builder dispatches in the journal since 21.12.2026: 74 get the line.
(a) 6 of them name `./cmd/...`, which runs those tests: t-10858IMT, t-10906IMT, t-10930IMT, t-10931IMT, t-10932IMT, t-10944IMT. The line tells them it "stands in no named target".
(b) 14 more own only `_test.go` files or testdata under factory/tools, which no other package's tests run.
(c) `-run 'A|B' ./cmd/factory` is cut at the `|` inside the quotes, so the target is not seen.
(d) The advice "or ./..." is the full set, which CLAUDE.md keeps off this machine.
With the fix 54 of the 74 remain.

**K4. forge/tools/dispatch.py L91, builder.** "every boundary you add has a test row on each side of it" stands against `.claude/agents/builder.md`: "An internal boundary gets no test", and against its rule that a row over the budget is reported, not written. A builder cannot obey both. Fix: name limits and conditions on outside input, and the budget's exit.

**K5. forge/tools/dispatch.py L88, critic.** "a provider's secret variable in words (pre-commit refuses both)": of seven well-known names tried against the token rows of `factory/data/secret-patterns.yaml`, one is refused, the AWS secret key variable. As written it makes a critic blur names that pass. The first half also reads badly ("write a probe value shaped like a secret masked").

**K6. forge/tools/dispatch.py L128 and L130.** The block is headed "requirements of `dispatch.py new`"; its lines are what the code checks, and advice there says so ("not judged by `new`"). The two new lines do not. "(text our own earlier step changed included)" does not say in what it is included. Fix: three marked lines.

**K7. forge/tools/dispatch.py L1225.** `--role builder --role critic` prints a critic's header with exit 0, and every builder condition (test, card, owns, otherwise) is skipped. The printed header shows it, so the harm is small, but it is the loss this round closes and the list "given once" leaves it out. Fix: the same action. One test repeated the flag; it is changed.

**K8. forge/tools/dispatch.py L118.** "others hold no newline": `--changes "a<newline>b"` passes with exit 0 and prints a stray line `b: 1 outside owns ...`. Fix: the check takes `changes` in.

**K9. forge/tools/refs.py L31.** The word plan followed by `40,000 bytes`, the way this repository writes sizes, still gives the key 40. No such text stands in the tree today. Fix: a comma with three digits ends no key; `3.1,3.2` and `3, then` are still read.

## The two failing tests
Both fail in the main checkout too (5c9a9f1d7), run there and in the worktree. The cause is Windows, not the linked worktree and not this branch.
- `test_header_is_stored_and_reprinted`: it reads every file while the test itself holds the journal lock, and Windows refuses a read of the locked `.lock`. Fix: leave `.lock` out of the comparison.
- `test_absolute_in_repo_carrier_absent_at_both_names_both`: a path with backslashes is put into JSON text, so the file does not parse and `refs` answers 2. Fix: `tmp_path.as_posix()`.
The branch already changes both files, so the fixes go in this round; with them both pass.

## Standing questions
- Q1 fit to the spec: fit_with_fixes -- K1, K2, K3
- Q2 silent points: fit_with_fixes -- the error on a failed load went the unsafe way (K2)
- Q3 seams: fit -- additions are local; the flags are joined once, before any reader
- Q4 class completeness: fit_with_fixes -- K7 (the last flag that loses a value), K8, K9
- Q5 tests: fit -- three probes killed; about 80 test lines against 113 code lines; no row to cut. Row `("a", "a")` of `test_unjoined_flags_once_and_one_line` repeats the class of `("a", "b")`: cut it first if lines are needed
- Q6 DUPLICATION AND CONSISTENCY: fit -- `go_toolchain` is a second reader of the toolchain line beside `factory_build.py::toolchain`; its docstring says why, and that one refuses a wrong version, so a wrong value cannot pass. The requirement line on rules repeats a bullet of COORDINATOR, Dispatch form; `new --help` prints only the block, and row F12 orders it there
- Q7 CODE QUALITY: fit_with_fixes -- K2, a docstring that is not true; no new function over 60 lines or 3 levels
- Q8 hygiene: fit -- LF kept, no Cyrillic in the added lines
- Q9 ratchets: fit -- no baseline or budget row in the diff
- Q10 architecture: fit_with_fixes -- the commits name no invariant; the diff touches AR-27 and AR-28 (an unknown is reported by name), broken in K2: name them in the fix commit. VARIETY: K2 stops a stage on an unknown
- Q11 judgment in code: fit -- facts and clauses only, nothing is refused on a judgment
- Q12 one road: fit -- the cloud host is a data row (`CLOUD_HOSTS`), the Go words hang on owned paths. Factory node: n/a, forge tools only
- otherwise: fit_with_fixes -- tried: a tool type with a role word (K1); a load error outside the list (K2); a target form outside the pattern (K3); no toolchain line or two: the words are left out and the PATH words stay; `--role` twice (K7); a blank joined value: `missing: edges`

class completeness: axes walked: every flag of `new` for a repeat and for a newline; launch types by description form; load errors by kind; Go target forms; number forms after the plan word. Neighbours: both Windows test defects. In another owner's file, for the Lead's F13 edit of `forge/CLOUD.md`: "into every worker's dispatch" (First command) and "in a worker's dispatch too" (What the host lacks) still order by hand what `new` now prints; add after each "(`dispatch.py new` prints it on a cloud host)". For the toolchain words add "when the owns hold Go".

## Spot-checks
- Joined flag, later readers: the stored header equals the printed one; the `prepare` line holds only role, owns and dod, none of them joined; `retro.py` reads the `task:` and `role:` lines and counts prose after the header, and splits no edges on `;`.
- PLAN_KEY: `words.py::plan_key_ok` resolves `### <n>` headings; a search of the plan copy for items of three digits gives 0, and `git grep` for the plan word with three or more digits finds dates, line ranges, sizes, seconds and a hash, no key (control: the same search with one or two digits finds keys).
- Go clause: go-crap reads `go_cyclomatic` (15) through go_metrics, and its row is `local: false`: "refuses the same functions on CI only" is true. `go_checks.py cyclomatic` itself: known, not judged.
- Cloud words against `forge/CLOUD.md`: prefix, `GOTOOLCHAIN` before the package command and none for go_checks.py agree; the pin printed is go1.26.12, as in `factory/go.mod`.
- "the command's own tests run the changed packages too": `factory/cmd/factory` imports 14 of the packages under factory/tools directly; `changes` and `opened` come in through `collect` and `free`.
- Real builder shape (`factory/tools/free`): header, clauses and facts printed, exit 0.
- Role files against the clauses: K4 only. The cloud words reach a scout and a designer, who have no shell; they speak of commands a worker runs, so they order nothing false.

replacement texts: K1 to K9 and both test fixes re-read; not re-read: none. Traced: a real scout, a web-fetch with a task id, an Explore with none, `fetch:`; NameError in the hook; the 74 dispatches; a repeated `--role`; seven number forms.

## Trail
- probe 1: dispatch_line.py, `and role_word(payload) not in roles` dropped, `test_role_word_makes_a_worker` -- `outcome: killed` (2 failed, 1 passed)
- probe 2: dispatch.py, the condition of `Once` made False, `test_unjoined_flags_once_and_one_line` -- `outcome: killed` (2 failed, 2 passed)
- probe 3: dispatch.py, `joined` over the last value only, `test_joined_values` -- `outcome: killed` (1 failed)
- all by `mutate_once.py --root`; control before them: `8 passed in 4.91s`; `git status --porcelain` empty before and after
- fixes, in the clone: `412 passed in 205.96s` (test_dispatch_line, test_dispatch_checks, test_dispatch_paths, test_refs); `73 passed, 188 deselected` (test_token_tools, `-k "dispatch or prepare or journal_incomplete"`); `ci.py --only` suppress, lint and universality ok. Not run: the rest of test_token_tools, crap, CI
- CI: `gh pr list --head w/t-11277CWD` shows no pull request, so no CI run of this branch was read
- read: the whole diff, dispatch.py (head, `form_problems` to `envs`, `prepared` to the end), dispatch_line.py, CLOUD.md, TESTING.md, COORDINATOR Dispatch form, go_checks.py from `metrics` on, secret_scan.py head, the role files by search, the decisions table, the retro lines behind each row

## Fixes, against 46b8dd481
Code (`git diff -U0`):

```diff
--- a/forge/hooks/dispatch_line.py
+++ b/forge/hooks/dispatch_line.py
@@ -12 +12 @@ async launch result of this harness: toolUseResult {"isAsync":true,"status":"asy
-A launch whose agent type is no role of ours is a tool and gets no line, unless its description opens with a role word of ours and a colon
+A launch whose agent type is no role of ours is a tool and gets no line, unless its description opens with a role word of ours and a colon and its prompt holds a `task: t-<n>` header line
@@ -40,0 +41 @@ TASK = re.compile(r"(?<![A-Za-z0-9-])t-(\d+)(?:[A-Z]{3})?(?![^\W_])")
+HEADER = re.compile(r"^task:[ \t]*t-\d", re.M)  # the first line dispatch.py `new` prints, in the launch text itself
@@ -84 +85,2 @@ def not_a_worker(payload):
-    """L-75: a launch of web-fetch, Explore and the like is a tool, no worker: no task, no hand-back, so no line and no warning -- unless its description opens with a role word of ours.
+    """L-75: a launch of web-fetch, Explore and the like is a tool, no worker: no task, no hand-back, so no line and no warning -- unless its description
+    opens with a role word of ours and its prompt holds a dispatch header (a web-fetch `scout: spot check of t-9210 claim` is still a tool).
@@ -91 +93,3 @@ def not_a_worker(payload):
-    return bool(roles) and st not in roles and role_word(payload) not in roles
+    prompt = ti.get("prompt")
+    dispatched = role_word(payload) in (roles or ()) and isinstance(prompt, str) and HEADER.search(prompt)
+    return bool(roles) and st not in roles and not dispatched
--- a/forge/tools/dispatch.py
+++ b/forge/tools/dispatch.py
@@ -60 +60 @@ PATHS = ("given", "owns")
-ONCE = ("task", "handoff", "dod", "docs", "card", "carry-skip", "worktree-base", "session", "seed-from")
+ONCE = ("role", "task", "handoff", "dod", "docs", "card", "carry-skip", "worktree-base", "session", "seed-from")
@@ -88,2 +88,2 @@ ROLE_CLAUSES = {
-    "critic": ("; in the verdict write a probe value shaped like a secret masked and a provider's secret variable in words (pre-commit refuses "
-               "both); a count or a match you call exact carries the condition under which it is"),
+    "critic": ("; in the verdict mask a probe value shaped like a secret and name the AWS secret key variable in words, not by its literal name "
+               "(pre-commit refuses both); a count or a match you call exact carries the condition under which it is"),
@@ -91 +91,2 @@ ROLE_CLAUSES = {
-    "builder": "; every boundary you add has a test row on each side of it; stop only a process you started, by its pid"}
+    "builder": ("; a limit or condition you add on outside input has a test row on each side of it, a row over the test budget reported as not "
+                "written; stop only a process you started, by its pid")}
@@ -98,0 +100,2 @@ CLOUD_CLAUSE = ("; cloud host: every python, git commit and git push command sta
+CLOUD_UNKNOWN = ("; whether this is a cloud host is not judged (forge/hooks/session_start.py not loadable): on one, forge/CLOUD.md gives the "
+                 "prefix of every command")
@@ -128,3 +131,4 @@ REQUIREMENTS = (
-    "- a class is stated by its cause, a protected thing by a rule with its allowed error direction (text our own earlier step changed "
-    "included); a list of forms gives only test rows",
-    "- work that rests on another branch names the branch and its commit",
+    "- not judged by `new`: state a defect class by its cause, not by its symptom",
+    "- not judged by `new`: state what is protected as a rule with its allowed error direction, never as a list of forms; "
+    "it also covers text that an earlier step of ours changed",
+    "- not judged by `new`: work that rests on another branch names that branch and its commit",
@@ -490 +494 @@ def form_problems(a):
-    bad += ["--%s holds a newline; an entry is one line" % f for f in ("unknowns", "otherwise") if any(re.search(r"[\r\n]", x) for x in getattr(a, f, None) or [])]
+    bad += ["--%s holds a newline; an entry is one line" % f for f in ("unknowns", "otherwise", "changes") if any(re.search(r"[\r\n]", x) for x in getattr(a, f, None) or [])]
@@ -572 +576,2 @@ def on_cloud():
-    """session_start.py's own reading of CLOUD_HOSTS. A hook that cannot be loaded: no clause, never a crash."""
+    """session_start.py's own reading of CLOUD_HOSTS. A hook that cannot be loaded, for any reason: None, which
+    cloud_clause says (caps_line's rule), never a crash."""
@@ -575,2 +580,2 @@ def on_cloud():
-    except (OSError, SyntaxError, ImportError, AttributeError):
-        return False
+    except Exception:  # as caps_line: the header is printed either way
+        return None
@@ -587,2 +592,3 @@ def cloud_clause(root, rels):
-    if not on_cloud():
-        return ""
+    cloud = on_cloud()
+    if not cloud:
+        return CLOUD_UNKNOWN if cloud is None else ""
@@ -742 +748,2 @@ GO_TEST = re.compile(r"\bgo(?:\s+-C\s+\S+)?\s+test\b([^;&|`]*)")
-CMD_TESTS = re.compile(r"\./cmd/factory(?![\w-])|(?<![\w./])\./\.\.\.")  # a target that runs the command's own tests
+QUOTED = re.compile(r"'[^']*'|\"[^\"]*\"")  # a -run pattern may hold `|`, which ends no command inside quotes
+CMD_TESTS = re.compile(r"\./cmd/(?:factory(?![\w-])|\.\.\.)|(?<![\w./])\./\.\.\.")  # a target that runs the command's own tests
@@ -744 +751 @@ CMD_TESTS_LINE = ("go test: the command's own tests in ./cmd/factory run the cha
-                  "-- name ./cmd/factory or ./... in the DoD's go test (a fact, nothing is refused)")
+                  "-- name ./cmd/factory in the DoD's go test (./... is the full set, CI runs it; a fact, nothing is refused)")
@@ -944 +951,2 @@ def go_test_lines(a, dod, rels):  # retro bd3b7f8f: two tests of ./cmd/factory f
-    if a.role != "builder" or not any((NEW.sub("", r) + "/").startswith("factory/tools/") for r in rels):
+    owned = [NEW.sub("", r) + "/" for r in rels]  # a test file or its data reaches no other package's tests
+    if a.role != "builder" or not any(q.startswith("factory/tools/") and not q.endswith("_test.go/") and "/testdata/" not in q for q in owned):
@@ -946 +954 @@ def go_test_lines(a, dod, rels):  # retro bd3b7f8f: two tests of ./cmd/factory f
-    runs = GO_TEST.findall(" ".join(TICKS.findall(dod or "")))
+    runs = GO_TEST.findall(QUOTED.sub("", " ".join(TICKS.findall(dod or ""))))
@@ -1225,2 +1233,2 @@ def main(argv=None):
-    n.add_argument("--role", required=True, help="one of: " + ", ".join(ROLES))
-    for f in ONCE:
+    n.add_argument("--role", required=True, action=Once, help="one of: " + ", ".join(ROLES))
+    for f in ONCE[1:]:
--- a/forge/tools/refs.py
+++ b/forge/tools/refs.py
@@ -30,2 +30,2 @@ FILE_REF = re.compile(r"(?<![\w./\\-])[\w./\\-]*?[\w-]\.[A-Za-z]\w*:" + NUM + r"
-# the number has at most two digits: "plan 1234 bytes" is a count, no key (retro sweep F5)
-PLAN_KEY = re.compile(r"(?<![\w.-])plan (\d{1,2}[^\W\d_]?(?:\.\d+)?)(?![\w:]|\.\d)")
+# the number has at most two digits: "plan 1234 bytes" and "plan 40,000 bytes" are counts, no key (retro sweep F5)
+PLAN_KEY = re.compile(r"(?<![\w.-])plan (\d{1,2}[^\W\d_]?(?:\.\d+)?)(?![\w:]|\.\d|,\d{3}(?!\d))")
```

Tests:

```diff
--- a/forge/tests/test_dispatch_checks.py
+++ b/forge/tests/test_dispatch_checks.py
@@ -86 +86 @@ FACTS += [pytest.param("builder", (own,), ["--dod", "`%s`" % dod], [("run the ch
-                                             ("factory/tools/a.go (new)", "go test ./...", 0), ("factory/own.go", "go test ./tools/x", 0)])]
+                                             ("factory/tools/a.go (new)", "go test ./...", 0), ("factory/tools/a.go (new)", "go test -run 'A|B' ./cmd/...", 0), ("factory/tools/a_test.go (new)", "go test ./tools/x", 0), ("factory/own.go", "go test ./tools/x", 0)])]
--- a/forge/tests/test_dispatch_line.py
+++ b/forge/tests/test_dispatch_line.py
@@ -109,3 +109,6 @@ def test_non_forge_agent_type_is_silent(tmp_path, st):
-@pytest.mark.parametrize("desc,n,told", [("scout: t-2109 x", 1, False), ("scout: no id", 0, True), ("fetch: t-2109 x", 0, False)])
-def test_role_word_makes_a_worker(tmp_path, desc, n, told):  # retro e2b4c431: a scout started as general-purpose left no line
-    r = launch(tmp_path, typed(desc, "general-purpose"))
+@pytest.mark.parametrize("desc,prompt,n,told", [("scout: t-2109 x", "task: t-2109\nrole: scout", 1, False), ("scout: no id", "task: t-2109", 0, True),
+                                                ("fetch: t-2109 x", "task: t-2109", 0, False), ("scout: spot check of t-2109 claim", "Fetch the page", 0, False)])
+def test_role_word_makes_a_worker(tmp_path, desc, prompt, n, told):  # retro e2b4c431: a scout started as general-purpose left no line
+    p = json.loads(typed(desc, "general-purpose"))
+    p["tool_input"]["prompt"] = prompt
+    r = launch(tmp_path, json.dumps(p))
@@ -255 +258 @@ def test_header_is_stored_and_reprinted(tmp_path, capsys, monkeypatch):
-    before = {f: f.read_bytes() for f in tmp_path.rglob("*") if f.is_file()}
+    before = {f: f.read_bytes() for f in tmp_path.rglob("*") if f.is_file() and f.name != ".lock"}
@@ -257 +260 @@ def test_header_is_stored_and_reprinted(tmp_path, capsys, monkeypatch):
-    assert before == {f: f.read_bytes() for f in tmp_path.rglob("*") if f.is_file()} and called(tmp_path, capsys, ["header", "a" * 64])[0] == 1
+    assert before == {f: f.read_bytes() for f in tmp_path.rglob("*") if f.is_file() and f.name != ".lock"} and called(tmp_path, capsys, ["header", "a" * 64])[0] == 1
--- a/forge/tests/test_dispatch_paths.py
+++ b/forge/tests/test_dispatch_paths.py
@@ -458 +458 @@ def test_joined_values(tmp_path, capsys):  # expected from: retro sweep 28.12.20
-CLAUSES = {"gone between two calls": "designer", "secret masked": "critic", "boundary you add": "builder"}  # expected from: retro sweep F12, F11
+CLAUSES = {"gone between two calls": "designer", "shaped like a secret": "critic", "on each side of it": "builder"}  # expected from: retro sweep F12, F11
--- a/forge/tests/test_refs.py
+++ b/forge/tests/test_refs.py
@@ -81 +81 @@ ROWS = [
-    pytest.param({"rules/r.md": "cites plan 3.11, plan 12a and plan 1234 bytes\n", PLAN: "### 3. Plan\n11. x\n### 12a. y\n"}, {}, ["check"], 0, "green", id="plan-digits"),
+    pytest.param({"rules/r.md": "cites plan 3.11, plan 12a and plan 1234 bytes, plan 40,000 bytes\n", PLAN: "### 3. Plan\n11. x\n### 12a. y\n"}, {}, ["check"], 0, "green", id="plan-digits"),
@@ -207 +207 @@ def test_absolute_in_repo_carrier_absent_at_both_names_both(tmp_path, capsys, mo
-    root = str(tmp_path)
+    root = tmp_path.as_posix()  # a backslash of a Windows path breaks the JSON of WORDS
--- a/forge/tests/test_token_tools.py
+++ b/forge/tests/test_token_tools.py
@@ -737 +737 @@ def test_dispatch_check_carry_ids(tmp_path, line, ledger, word):
-def new(root, owns, session="s1", extra=()):
+def new(root, owns, session="s1", extra=(), role="builder"):
@@ -743 +743 @@ def new(root, owns, session="s1", extra=()):
-    args[args.index("--session") + 1] = session  # a repeated single-value flag is refused
+    args[args.index("--session") + 1], args[2] = session, role  # a repeated single-value flag is refused
@@ -783 +783 @@ def test_prepare_never_demotes_a_live_task_and_reject_frees_the_area(tmp_path):
-    assert new(tmp_path, ["r.md"], extra=["--task", t9, "--role", "critic"])[0] == 0 and (t9 + "@s1 RESULT PENDING") in run("journal.py", ["open"], tmp_path)[1]
+    assert new(tmp_path, ["r.md"], extra=["--task", t9], role="critic")[0] == 0 and (t9 + "@s1 RESULT PENDING") in run("journal.py", ["open"], tmp_path)[1]
```

blocker
