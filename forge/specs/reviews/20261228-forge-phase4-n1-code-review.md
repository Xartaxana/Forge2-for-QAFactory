# Code review: phase 4, N1, a result that is a text (t-11460ZSB; d0203a6a9 over dfc464f1c)

phase 4 N1: fit_with_fixes -- the code does what the spec says and its nine edges hold; one natural launch loses the critic's rules in silence, two of the Lead's lines leave a gap at acceptance
failure_class: spec
blocking: 0; before merge: 5 (F1 to F5)
class completeness: axis 1 walked over role_lines, docs_lines, retry_rule, blocker_lines; the neighbours of F1 (the tree, the tree with prose, a list in one entry, the page alone) and of F2 (code with a text, two pages, a page changed, a page new) were run

## Findings

**F1, before merge. `.claude/skills/text-result/SKILL.md`, sending, line 6; `forge/docs/road.md`, the launch sentence. A critic given the tree gets no rules, and nothing says so.** Surface: the form of a critic's `given`. Ran, with the kind `notes`:
- `--given "<tree>/notes/a.md"`: the line and the section;
- `--given "<tree>"`: header, exit 0, no `text result:` line;
- `--given "<tree> at 1234 (branch w/tt): notes/a.md"`: the same silence.

The third is how the dispatch of this very review is written. `result_paths` takes one path from an entry, as `judge` does, and should: a line for every tree would give each code critic the rules for texts. So the words must say it; road.md promises the lines without the condition. Patch 1.

**F2, before merge. SKILL.md, acceptance, the `--run` line. A task with code and a text can be accepted with no check of the code.** Sending puts the code's check first and the ids after ` && `. Only `acceptance` is printed at the return, and its command holds the ids alone. `journal.py::witness` compares it with the DoD and only prints `run differs from the dispatched DoD`; the accept goes on (read, not run: my duties forbid an accept). The joined form works under cmd.exe: a failing check first gives exit 3, no ids. Patch 1.

**F3, before merge. SKILL.md, acceptance, "No page in main". For a new page written with its text the line says two things:** "name the text alone", then "both ids from HEAD". This is the first text task of a new project. The accept may then keep no id of the page that judged. Patch 1 parts the cases; "do first what main's page asks" stays.

**F4, before merge. `forge/tools/journal.py::acceptance_lines` is a second reader of one key.** `journal.py::own_key` already does this very read, silent on other keys, a fault turned into `Refused`. Its text ends in "no id is issued", so it needs a tail. `OSError` there is dead: `project.py::_bytes` turns it into `Broken`, `dispatch.py::read_text` returns a reason. Patch 1, two lines less in the tools.

**F5, before merge, the Lead's. `forge/mechanisms.json` has no row for the skill; section 6 asks for one.** The return note leaves the rows to the Lead. Without it the page is a duty with no detector named. Ready row:

```json
{"id": ".claude/skills/text-result/SKILL.md", "protects": "a text is accepted only as read whole, judged by the project's page, each claim led to its source.", "origin": "L-705ZSB, phase 4 of 28.12.2026.", "cost": "about 2 KB at a text task's launch and at its return.", "pays": "the builder, the critic and the acceptor of a text.", "detector": "calibration check 6.", "skip": "printed by `dispatch.py new` and at a return; a text the session wrote itself: on discipline."}
```

**F6, small: rows that repeat a check.** In `test_dispatch_checks.py`: the page as a folder (the wording is `read_text`'s, held by `test_dispatch_paths.py`, "a directory, not read"), the critic given `""`, the kinds `[]`. In `test_project.py`: null (the row `names=None` holds it), `kind=1`, the extra field: judges shared by all keys. The spec asked for `../x` alone; I keep `path: "."` too, the only row that ties `path` to its judge. Patch 2: 61 added lines become 56.

## The Lead's question: "not judged" at each return

Not noise; leave it. With the key absent, `new` stops with exit 2, so no task is issued. The line can come only at the return of a task issued before the tools changed, or with a data file broken since. Phase 3's rule K4 (N4) adds the key in the run that brings the tools. So this is a short state, not a standing one, and the return is stored. If a release went out before N4, every updated project would stop at its first `new`: the order in section 4 of the spec is load-bearing.

What each command says without the key: `new` one line, exit 2; `project.py check` the same line, `red, 1 problems`; `context` works and names the key; a return on a task with owns prints one line, exit 0; one with no owns prints nothing.

## The Lead's three lines

- Two pages over one text: right. Three ids, exit 0, a path with a space in double quotes too.
- Code in the same task (sending): right; its other half is missing at acceptance (F2).
- The page changed with its text (acceptance): right for a page main has; wrong for a new one (F3).

## What can go

The patches take off 7 lines: 5 of tests, 2 of code. Beyond them, nothing I ask for: the word `empty` for a page (one line of code, one row), and "Two kinds over one text: name both pages", since the return prints a line for each page. Both cheap; I would keep them.

## Questions

- Q1 fit: fit -- the skill equals section 2 of the spec to the byte, road.md section 3; a page absent, empty, a folder, the skill gone: said, exit 0.
- Q2 silent points: fit -- a kind's page lying in another kind's folder gets the rules for a text: words too many, the allowed direction.
- Q3 seams: fit -- additive; the key stands last but two in the data file, the row beside its like.
- Q4 class: F1, F2 with their neighbours; no other found.
- Q5 tests: fit_with_fixes -- F6. Three mutants killed; expected values come from the spec's texts and invented pages; no defect item, so no red-before line owed. The phase branch adds 1136 test lines to 1501 in tools and hooks: within TESTING item 5.
- Q6 duplication: fit_with_fixes -- F4. Else none found: grep `project\.read(` over tools, hooks, board, 23 hits; `section`, `related`, `read_text`, `entry`, `candidate`, `rel_owns` are reused.
- Q7 code quality: fit -- three functions under 20 lines, nesting at most 3; the dead `OSError` is in F4.
- Q8 hygiene: fit -- LF as before, no Cyrillic in shipped text.
- Q9 ratchets: no baseline row in the diff.
- Q10 variety: fit -- a path no kind names goes as before; nothing blocks.
- Q11 judgment in code: fit -- code picks which page to print, a role judges the text.
- Q12 one road: fit -- one key, one printer for both moments; nothing in `factory/`.
- docs: fit_with_fixes -- road.md, F1; its other sentences hold against the code.
- similar, friction: the builder's report was not given to me beyond the dispatch; not judged.

## Spot-checks

- No kind named: a builder, a critic and a scout by `new`, a dispatch and return for the first two, in clones of base and head: 120 lines each, equal but for the head's id, the times and the clone's folder. Control: the same calls with kinds print the new lines.
- `notes/b.md (new)` with `notes/RULES.md` owned: one line. The page alone, or with a source: none.
- CI: pull request 375 stands on 68b01c003, without this commit. The builder's `ci.py --local` exit 0 is taken from the dispatch; no tail was attached.

## Patches

Both apply to d0203a6a9. The skill's three lines must go into section 2 of the spec too, and the road.md sentence into section 3, or the DoD "the texts equal" turns false.

Patch 1, words and code:

```diff
diff --git a/.claude/skills/text-result/SKILL.md b/.claude/skills/text-result/SKILL.md
index 7199bbd51..2d8415a48 100644
--- a/.claude/skills/text-result/SKILL.md
+++ b/.claude/skills/text-result/SKILL.md
@@ -17,3 +17,3 @@ What counts as enough, which source wins and who must say yes stand on that page
 - `--edges`: for whom, in which language, what to cover, how long. The worker cannot guess these.
-- A critic is given the text in the task's tree, the page, the sources, the output of the `--dod`, and the builder's list of claims and `edges:`.
+- A critic is given each text by its own path in the task's tree (the tree alone brings no rules), the page, the sources, the `--dod` output, the builder's list of claims and `edges:`.
 - A text you wrote yourself has no builder: send it to a critic, accept it on that task and read `acceptance` here, for no return prints it.
@@ -58,5 +58,5 @@ What counts as enough, which source wins and who must say yes stand on that page
 - Where the page asks for a person's yes, show this text and accept only after the yes, its name and day in the note. Till then the task stays open, other work goes on.
-- Accept with `--run "git diff --quiet HEAD -- <text> && git rev-parse HEAD:<text> main:<page>"`: the ids say which text was accepted, your note that it was read.
+- Accept with `--run "git diff --quiet HEAD -- <text> && git rev-parse HEAD:<text> main:<page>"`, after the check of any code and ` && `: the ids say which text, your note that it was read.
 - A text that stood before passes that command untouched: where work was asked, `git diff main HEAD -- <text>` must show it.
-- No page in main: name the text alone. The task changes the page too: first what main's page asks for a change of itself, then judge by the new one, both ids from HEAD.
+- The task writes the page too: do first what main's page, if any, asks for a change of itself, then judge by the new one, both ids from HEAD. No page at all: the text's id alone.
 - The note: `read whole; sources <opened> of <all>; critic: <file, or none -- why>`. It holds 300 characters: what is longer goes in a file it names.
diff --git a/forge/docs/road.md b/forge/docs/road.md
index c9aa82824..adc65f4b0 100644
--- a/forge/docs/road.md
+++ b/forge/docs/road.md
@@ -47,3 +47,3 @@ A `path` is a folder or one file, never the whole repository.
 
-The launch text of a builder and a critic then names that page and holds the rules for a text; when the return is recorded, `journal.py` prints how to accept one.
+The launch text of a builder that owns such a text, or of a critic given its path, then names that page and holds the rules for a text; when the builder's return is recorded, `journal.py` prints how to accept one.
 
diff --git a/forge/tools/journal.py b/forge/tools/journal.py
index ca41a23a2..4c3fc4dc6 100644
--- a/forge/tools/journal.py
+++ b/forge/tools/journal.py
@@ -353,3 +353,3 @@ def main_root(root):
 
-def own_key(root, key):
+def own_key(root, key, tail="; no id is issued"):
     """One value of the project's data file, or Refused. Late import: hooks load this module where project.py is not beside it."""
@@ -359,3 +359,3 @@ def own_key(root, key):
     except project.Broken as exc:
-        raise Refused("%s; no id is issued" % exc)
+        raise Refused("%s%s" % (exc, tail))
 
@@ -759,7 +759,5 @@ def acceptance_lines(root, task, entries):
     import dispatch  # late: dispatch.py imports this module
-    import project
     try:
-        kinds = project.read(root, ("results",), out=lambda text: None)["results"]
-        return dispatch.result_lines(root, kinds, paths, "acceptance")
-    except (project.Broken, OSError) as exc:
+        return dispatch.result_lines(root, own_key(root, "results", ""), paths, "acceptance")
+    except Refused as exc:
         return ["text result: not judged: %s" % exc]
```

Patch 2, tests:

```diff
diff --git a/forge/tests/test_dispatch_checks.py b/forge/tests/test_dispatch_checks.py
index a6d5d3e9c..cd210abd2 100644
--- a/forge/tests/test_dispatch_checks.py
+++ b/forge/tests/test_dispatch_checks.py
@@ -390,15 +390,12 @@ SAY = NOTE + " -- %s: go by `edges:` and say so"
 
-@pytest.mark.parametrize("role,paths,page,kinds,want", [
-    ("builder", ["notes/rye.md (new)"], b"r", TEXTS, [NOTE, "  b-rule"]),
-    ("critic", ["{r}/notes/\u00e9.md"], b"r", TEXTS, [NOTE, "  c-rule"]),
-    ("critic", ["`my answers/q.md`", "notes/\u00e9.md -- the draft"], b"r", TEXTS, [NOTE, ANSWER, "  c-rule"]),
-    ("builder", ["notes"], "gone", TEXTS, [SAY % "absent, not read", "  b-rule"]),
-    ("builder", ["notes"], b"", TEXTS, [SAY % "empty", "  b-rule"]),
-    ("builder", ["notes"], None, TEXTS, [SAY % "a directory, not read", "  b-rule"]),
-    ("builder", ["notes"], "no skill", TEXTS, [NOTE, "  rule not printed: %s absent, not read" % SKILL]),
-    ("builder", ["notes2/x.md (new)", "notes/RULES.md"], b"r", TEXTS, []),
-    ("scout", ["notes/\u00e9.md"], b"r", TEXTS, []),
-    ("critic", [""], b"r", TEXTS, []),
-    ("builder", ["notes"], b"r", [], [])])
-def test_a_text_gets_its_page_and_rules(tpl, tmp_path, capsys, role, paths, page, kinds, want):
+@pytest.mark.parametrize("role,paths,page,want", [
+    ("builder", ["notes/rye.md (new)"], b"r", [NOTE, "  b-rule"]),
+    ("critic", ["{r}/notes/\u00e9.md"], b"r", [NOTE, "  c-rule"]),
+    ("critic", ["`my answers/q.md`", "notes/\u00e9.md -- the draft"], b"r", [NOTE, ANSWER, "  c-rule"]),
+    ("builder", ["notes"], "gone", [SAY % "absent, not read", "  b-rule"]),
+    ("builder", ["notes"], b"", [SAY % "empty", "  b-rule"]),
+    ("builder", ["notes"], "no skill", [NOTE, "  rule not printed: %s absent, not read" % SKILL]),
+    ("builder", ["notes2/x.md (new)", "notes/RULES.md"], b"r", []),
+    ("scout", ["notes/\u00e9.md"], b"r", [])])
+def test_a_text_gets_its_page_and_rules(tpl, tmp_path, capsys, role, paths, page, want):
     root = tmp_path / "r"
@@ -406,3 +403,3 @@ def test_a_text_gets_its_page_and_rules(tpl, tmp_path, capsys, role, paths, page
     seeded(root)
-    keyed(root, results=kinds)
+    keyed(root, results=TEXTS)
     for rel in ("notes/\u00e9.md", "my answers/q.md"):
diff --git a/forge/tests/test_project.py b/forge/tests/test_project.py
index f15a3f87d..47fdfa284 100644
--- a/forge/tests/test_project.py
+++ b/forge/tests/test_project.py
@@ -78,5 +78,3 @@ def sized(size):
     (doc(names=GOOD["names"] + GOOD["names"][:1]), {"names"}, "row 3"), (doc(product_scope="forge"), {"product_scope"}, "forge"),
-    (doc(results=None), {"results"}, "write [] for none"), (doc(results=[dict(TEXT, kind=1)]), {"results"}, "non-empty text"),
     (doc(results=[dict(TEXT, page="../x")]), {"results"}, "leaves"), (doc(results=[dict(TEXT, path=".")]), {"results"}, "empty or . part"),
-    (doc(results=[dict(TEXT, oven=1)]), {"results"}, "extra field"),
     (doc(product_root="a\\b"), {"product_root"}, "a/b"), (doc(product_root="/a"), {"product_root"}, "leaves the repository"),
```

replacement texts: F1 to F6 re-read in place, F2's sentence corrected once; not re-read: none. Traced with patch 1: a return on a text, on code, on the page alone, with no owns; the key absent, the file absent, the file broken: each as before it.

probe: `mutate_once.py` in my copy, control 14 passed:
- `result_lines`, the page's own exception dropped: outcome: killed
- `result_paths`, the whole text no longer read first: outcome: killed
- `acceptance_lines`, `project.Broken` no longer caught: outcome: killed

## Trail

Read: the spec and the plan verdict whole; the diff whole; `dispatch.py`, `journal.py`, `project.py`, `TESTING.md`, `siblings.md`, `ROLES.md`, `COORDINATOR.md`, `mechanisms.json`, the phase 3 spec in part.
Ran, in the scratch folder `t-11460ZSB-1`: `dispatch.py new`, `context`, `journal.py` dispatch and return, `project.py check`; the skill's git commands under cmd.exe; the four test files with both patches on a fresh clone: `407 passed in 121.02s`; `refs.py check`: green.
Not done: no live role (the Lead's run); no accept; `ci.py --local` with the patches. The tree under review is clean at d0203a6a9.

## Fixes checked by the Lead (5703d2438 over d0203a6a9, border 0)

- F1, F2, F3 fixed: SKILL.md and road.md, patch 1 as given; the same lines stand in sections 2 and 3 of the spec, the skill equals section 2 to the byte.
- F4 fixed: `own_key` takes its tail, its two other callers pass none and keep their wording; the second reader is gone.
- F5 fixed: the row stands beside product-docs, its cost with the counted lines; the four tools' rows carry today's counts.
- F6 fixed: patch 2 as given.
- Q1 fit: only what the fixes name. Q2, Q3, Q4: no new silent point, seam or sibling. Q5: the rows taken out are those F6 lists. Q6, Q7: one reader less. Q8: LF, no Cyrillic. Q9: no baseline row. Q10, Q11, Q12: as before.
- Border: no new function, branch, state or write path; one parameter with a default, as patch 1 gives it.
- Ran: the four test files, 407 passed; `ci.py --local --head HEAD` exit 0; `vulture_ratchet.py` exit 0.
- Not run live: the three changed lines of the skill (the live run of section 8 came before them).
